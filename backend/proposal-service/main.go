package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db          *gorm.DB
	rdb         *redis.Client
	kafkaReader *kafka.Reader
	kafkaWriter *kafka.Writer
)

type Proposal struct {
	ID            uint      `gorm:"primaryKey" json:"-"`
	DisplayID     string    `gorm:"-" json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	DeadlineTime  int64     `json:"deadlineTime"`
	IsClosed      bool      `json:"isClosed"`
	YesVotes      uint      `json:"yesVotes"`
	NoVotes       uint      `json:"noVotes"`
	CreateTime    time.Time `json:"createTime"`
	HideVotes     bool      `json:"hideVotes"`
	IsAnonymous   bool      `json:"isAnonymous"`
	HasVoted      bool      `gorm:"-" json:"hasVoted"` // not persisted, computed per request
}

type VoterWhitelist struct {
	Address  string `gorm:"primaryKey" json:"address"`
	IsActive bool   `json:"isActive"`
}

type VoteRecord struct {
	VoterAddress string    `gorm:"primaryKey;column:voter_address" json:"voterAddress"`
	ProposalID   uint      `gorm:"primaryKey;column:proposal_id" json:"proposalId"`
	Support      bool      `json:"support"`
	VoteTime     time.Time `json:"voteTime"`
}

func initNacos() {
	url := "http://127.0.0.1:8848/nacos/v1/ns/instance?serviceName=proposal-service&ip=127.0.0.1&port=8082"
	var err error
	var resp *http.Response
	for i := 0; i < 15; i++ {
		resp, err = http.Post(url, "application/x-www-form-urlencoded", nil)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		log.Printf("Failed to register proposal-service to Nacos, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil || resp.StatusCode != 200 {
		log.Fatalf("Failed to register proposal-service to Nacos after retries: %v", err)
	}
	log.Println("Proposal Service registered to Nacos.")
}

func initDB() {
	dsn := "root:123456@tcp(127.0.0.1:3307)/voting_dapp?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	for i := 0; i < 15; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Failed to connect database, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect database after retries: %v", err)
	}

	// Auto Migrate
	db.AutoMigrate(&Proposal{}, &VoterWhitelist{}, &VoteRecord{})
}

func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

func initKafka() {
	kafkaReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"127.0.0.1:9093"},
		Topic:   "block-mined-topic",
		GroupID: "proposal-group",
	})
	
	kafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP("127.0.0.1:9093"),
		Topic:    "create-proposal-topic", // Used for all transactions to chain
		Balancer: &kafka.LeastBytes{},
	}
}

func consumeBlockMined() {
	for {
		m, err := kafkaReader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading from Kafka: %v", err)
			continue
		}

		blockHeightStr := string(m.Value)
		blockHeight, err := strconv.ParseUint(blockHeightStr, 10, 64)
		if err == nil {
			log.Printf("Received new block height: %d", blockHeight)
			// Cache block height in Redis for frontend to query
			rdb.Set(context.Background(), "current_block", blockHeightStr, 30*time.Second)
		}
	}
}

func checkDeadlinesPeriodic() {
	for {
		now := time.Now().Unix()
		result := db.Model(&Proposal{}).Where("deadline_time <= ? AND is_closed = ?", now, false).Update("is_closed", true)
		if result.RowsAffected > 0 {
			log.Printf("Closed %d expired proposals.", result.RowsAffected)
		}
		time.Sleep(5 * time.Second)
	}
}

func parseProposalID(idStr string) (uint, error) {
	targetStr := idStr
	if len(idStr) >= 10 {
		targetStr = idStr[8:]
	}
	val, err := strconv.ParseUint(targetStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(val), nil
}

func getProposals(c *gin.Context) {
	voterAddress := c.Query("voter")
	role := c.Query("role")
	var proposals []Proposal
	db.Order("create_time desc").Find(&proposals)

	if voterAddress != "" {
		var records []VoteRecord
		db.Where("voter_address = ?", voterAddress).Find(&records)
		votedMap := make(map[uint]bool)
		for _, r := range records {
			votedMap[r.ProposalID] = true
		}
		for i := range proposals {
			proposals[i].HasVoted = votedMap[proposals[i].ID]
		}
	}

	for i := range proposals {
		proposals[i].DisplayID = fmt.Sprintf("%s%02d", proposals[i].CreateTime.Format("20060102"), proposals[i].ID)
		// If hideVotes is true and proposal is not closed and requester is not admin, hide the vote numbers
		if proposals[i].HideVotes && !proposals[i].IsClosed && role != "ADMIN" {
			proposals[i].YesVotes = 0
			proposals[i].NoVotes = 0
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Success", "data": proposals})
}

func createProposal(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	hideVotesStr := c.PostForm("hideVotes")
	hideVotes := hideVotesStr == "true"
	isAnonymousStr := c.PostForm("isAnonymous")
	isAnonymous := isAnonymousStr == "true"
	
	var deadlineTime int64
	deadlineStr := c.PostForm("deadline")
	if deadlineStr != "" {
		deadlineVal, err := strconv.ParseInt(deadlineStr, 10, 64)
		if err == nil && deadlineVal > 0 {
			if deadlineVal > 9999999999 {
				deadlineTime = deadlineVal / 1000 // Convert ms to s
			} else {
				deadlineTime = deadlineVal
			}
		}
	}

	if deadlineTime <= 0 {
		durationStr := c.PostForm("duration")
		if durationStr == "" {
			durationStr = c.PostForm("blockDuration")
		}

		durationMinutes, _ := strconv.ParseInt(durationStr, 10, 64)
		if durationMinutes <= 0 {
			durationMinutes = 10
		}

		deadlineTime = time.Now().Unix() + durationMinutes * 60
	}

	proposal := Proposal{
		Title:        title,
		Description:  description,
		DeadlineTime: deadlineTime,
		HideVotes:    hideVotes,
		IsAnonymous:  isAnonymous,
		CreateTime:   time.Now(),
	}
	db.Create(&proposal)

	// Publish to Kafka
	msg := fmt.Sprintf("%d|%s|%s|%d", proposal.ID, title, description, deadlineTime)
	err := kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte("create"),
			Value: []byte(msg),
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to send request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "提案已发起"})
}

func getProposalDetails(c *gin.Context) {
	id := c.Param("id")
	role := c.Query("role")
	proposalID, err := parseProposalID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的提案 ID"})
		return
	}
	var proposal Proposal
	if err := db.First(&proposal, proposalID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Proposal not found"})
		return
	}
	proposal.DisplayID = fmt.Sprintf("%s%02d", proposal.CreateTime.Format("20060102"), proposal.ID)
	
	// Hide votes if not closed and not admin
	if proposal.HideVotes && !proposal.IsClosed && role != "ADMIN" {
		proposal.YesVotes = 0
		proposal.NoVotes = 0
	}
	
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": proposal})
}

func getProposalVotes(c *gin.Context) {
	id := c.Param("id")
	role := c.Query("role")
	proposalID, err := parseProposalID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的提案 ID"})
		return
	}
	var proposal Proposal
	if err := db.First(&proposal, proposalID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Proposal not found"})
		return
	}

	// Logic for vote visibility
	if proposal.IsAnonymous {
		if role != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "该提案为匿名投票，不公开投票人信息"})
			return
		}
	} else {
		if role != "ADMIN" && !proposal.IsClosed {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "实名投票仅在投票截止后公开"})
			return
		}
	}

	var records []VoteRecord
	db.Where("proposal_id = ?", proposalID).Find(&records)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": records})
}

func submitVote(c *gin.Context) {
	voterAddress := c.PostForm("voterAddress")
	proposalIdStr := c.PostForm("proposalId")
	support := c.PostForm("support") // "true" or "false"

	proposalId, err := parseProposalID(proposalIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的提案 ID"})
		return
	}

	// 1. Check if voter is in whitelist
	var whitelist VoterWhitelist
	if err := db.First(&whitelist, "address = ?", voterAddress).Error; err != nil || !whitelist.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "您不在投票人白名单中。"})
		return
	}

	// 2. Check if proposal exists and is not closed
	var proposal Proposal
	if err := db.First(&proposal, proposalId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "提案不存在。"})
		return
	}
	if proposal.IsClosed {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "该提案的投票期限已结束。"})
		return
	}

	// 2.5 Check if already voted
	var existingRecord VoteRecord
	if err := db.First(&existingRecord, "voter_address = ? AND proposal_id = ?", voterAddress, proposalId).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "您已经对该提案投过票了。"})
		return
	}

	// Create vote record in DB
	isSupport := support == "true"
	record := VoteRecord{
		VoterAddress: voterAddress,
		ProposalID:   proposalId,
		Support:      isSupport,
		VoteTime:     time.Now(),
	}
	if err := db.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存投票记录失败"})
		return
	}

	// Update DB immediately for responsive UI
	if isSupport {
		db.Model(&proposal).Update("yes_votes", gorm.Expr("yes_votes + ?", 1))
	} else {
		db.Model(&proposal).Update("no_votes", gorm.Expr("no_votes + ?", 1))
	}

	// 3. Send to Kafka for actual signing and on-chain tx
	msg := fmt.Sprintf("%s|%d|%s", voterAddress, proposalId, support)
	_ = kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte("vote"),
			Value: []byte(msg),
		},
	)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"message": "投票成功上链",
	})
}

func addVoter(c *gin.Context) {
	address := c.PostForm("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Address missing"})
		return
	}

	var wl VoterWhitelist
	if err := db.First(&wl, "address = ?", address).Error; err != nil {
		wl = VoterWhitelist{Address: address, IsActive: true}
		db.Create(&wl)
	} else {
		db.Model(&wl).Update("is_active", true)
	}

	// Kafka
	_ = kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte("add-voter"),
			Value: []byte(address),
		},
	)

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "白名单添加成功"})
}

func removeVoter(c *gin.Context) {
	address := c.PostForm("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Address missing"})
		return
	}

	db.Model(&VoterWhitelist{}).Where("address = ?", address).Update("is_active", false)

	// Kafka
	_ = kafkaWriter.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte("remove-voter"),
			Value: []byte(address),
		},
	)

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "白名单移除成功"})
}

func getWhitelist(c *gin.Context) {
	var whitelist []VoterWhitelist
	// Return all (admin panel shows all with status, voter check filters by isActive)
	db.Find(&whitelist)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": whitelist})
}

func getBlock(c *gin.Context) {
	// Return a simple current block estimate via Redis, or fallback to 0
	ctx := context.Background()
	val, err := rdb.Get(ctx, "current_block").Result()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "block": 0})
		return
	}
	block, _ := strconv.ParseUint(val, 10, 64)
	c.JSON(http.StatusOK, gin.H{"code": 200, "block": block})
}

func manageProposal(c *gin.Context) {
	role := c.PostForm("role")
	if role != "ADMIN" {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "无权限"})
		return
	}

	idStr := c.Param("id")
	proposalId, err := parseProposalID(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的提案 ID"})
		return
	}

	var proposal Proposal
	if err := db.First(&proposal, proposalId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "提案不存在"})
		return
	}

	action := c.PostForm("action")
	if action == "close" {
		if proposal.IsClosed {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "该提案已结束"})
			return
		}
		db.Model(&proposal).Updates(map[string]interface{}{
			"is_closed":     true,
			"deadline_time": time.Now().Unix(),
		})
		
		// Send close to Kafka
		_ = kafkaWriter.WriteMessages(context.Background(),
			kafka.Message{
				Key:   []byte("close"),
				Value: []byte(fmt.Sprintf("%d", proposalId)),
			},
		)

		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "提案已立即停止"})
		return
	} else if action == "update_deadline" {
		if proposal.IsClosed {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "已结束的提案无法修改截止时间"})
			return
		}
		deadlineStr := c.PostForm("deadline")
		deadlineVal, err := strconv.ParseInt(deadlineStr, 10, 64)
		if err != nil || deadlineVal <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的截止时间"})
			return
		}
		
		if deadlineVal > 9999999999 {
			deadlineVal = deadlineVal / 1000
		}
		
		now := time.Now().Unix()
		if deadlineVal <= now {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "新截止时间不能早于当前时间"})
			return
		}

		db.Model(&proposal).Update("deadline_time", deadlineVal)
		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "截止时间已修改"})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "未知的管理操作"})
}


func main() {
	initNacos()
	initDB()
	initRedis()
	initKafka()

	go consumeBlockMined()
	go checkDeadlinesPeriodic()

	r := gin.Default()
	v1 := r.Group("/api/v1")
	{
		v1.GET("/proposals", getProposals)
		v1.POST("/proposals", createProposal)
		v1.GET("/proposals/:id", getProposalDetails)
		v1.POST("/proposals/:id/manage", manageProposal)
		v1.GET("/proposals/:id/votes", getProposalVotes)
		v1.POST("/vote", submitVote)
		v1.POST("/whitelist/add", addVoter)
		v1.POST("/whitelist/remove", removeVoter)
		v1.GET("/whitelist", getWhitelist)
		v1.GET("/block", getBlock)
	}

	log.Println("Proposal Service started on :8082")
	r.Run(":8082")
}
