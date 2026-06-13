package main

import (
	"crypto/ecdsa"
	"log"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB
var jwtSecret = []byte("super-secret-key-for-admin-fbs-voting")

type User struct {
	ID         uint   `gorm:"primaryKey"`
	Username   string `gorm:"unique;not null"`
	Password   string `gorm:"not null"`
	EthAddress string `gorm:"not null"`
	PrivateKey string `gorm:"type:text"`
	Role       string `gorm:"not null"`
	RealName   string `gorm:"type:varchar(100)"`
	Phone      string `gorm:"type:varchar(20)"`
}

func initDB() {
	dsn := "root:123456@tcp(127.0.0.1:3307)/voting_dapp?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	
	// Wait a bit for DB to be ready
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Failed to connect database, retrying in 2 seconds...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	db.AutoMigrate(&User{})

	seedUsers()
}

func seedUsers() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count > 0 {
		return // Already seeded
	}

	accounts := []string{
		"0x627306090abaB3A6e1400e9345bC60c78a8BEf57",
		"0xf17f52151EbEF6C7334FAD080c5704D77216b732",
		"0xC5fdf4076b8F3A5357c5E395ab970B5B54098Fef",
		"0x821aEa9a577a9b44299B9c15c88cf3087F3b5544",
		"0x0d1d4e623D10F9FBA5Db95830F7d3839406C6AF2",
		"0x2932b7A2355D6fecc4b5c0B6BD44cC31df247a2e",
		"0x2191eF87E392377ec08E7c08Eb105Ef5448eCED5",
		"0x0F4F2Ac550A1b4e2280d04c21cEa7EBD822934b5",
		"0x6330A553Fc93768F612722BB8c2eC78aC90B3bbc",
		"0x5AEDA56215b167893e80B4fE645BA6d5Bab767DE",
	}

	users := []User{
		{Username: "admin", Password: "123456", EthAddress: accounts[0], Role: "ADMIN"},
	}

	for i := 1; i <= 9; i++ {
		// user1, user2, ..., user9
		username := "user" + string(rune('0'+i))
		users = append(users, User{
			Username:   username,
			Password:   "123456",
			EthAddress: accounts[i],
			Role:       "USER",
		})
	}

	db.Create(&users)
	log.Println("Database seeded with 10 predefined users.")
}

func initNacos() {
	url := "http://127.0.0.1:8848/nacos/v1/ns/instance?serviceName=auth-service&ip=127.0.0.1&port=8081"
	var err error
	var resp *http.Response
	for i := 0; i < 15; i++ {
		resp, err = http.Post(url, "application/x-www-form-urlencoded", nil)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		log.Printf("Failed to register auth-service to Nacos, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil || resp.StatusCode != 200 {
		log.Fatalf("Failed to register auth-service to Nacos after retries: %v", err)
	}
	log.Println("Auth Service registered to Nacos.")
}

func login(c *gin.Context) {
	// Accept JSON or form data
	var input struct {
		Username string `json:"username" form:"username"`
		Password string `json:"password" form:"password"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid input"})
		return
	}

	var user User
	if err := db.Where("username = ? AND password = ?", input.Username, input.Password).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "用户名或密码错误"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      user.EthAddress, // Front-end needs the address to know who is logged in
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":     200,
		"message":  "登录成功",
		"token":    tokenString,
		"address":  user.EthAddress,
		"role":     user.Role,
		"realName": user.RealName,
		"phone":    user.Phone,
	})
}

func getUsers(c *gin.Context) {
	var users []User
	if err := db.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取用户列表失败"})
		return
	}
	// Hide passwords from listing for basic security
	type UserDTO struct {
		ID         uint   `json:"id"`
		Username   string `json:"username"`
		EthAddress string `json:"ethAddress"`
		Role       string `json:"role"`
		RealName   string `json:"realName"`
		Phone      string `json:"phone"`
	}
	var dtos []UserDTO
	for _, u := range users {
		dtos = append(dtos, UserDTO{
			ID:         u.ID,
			Username:   u.Username,
			EthAddress: u.EthAddress,
			Role:       u.Role,
			RealName:   u.RealName,
			Phone:      u.Phone,
		})
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": dtos})
}

func createUser(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	ethAddress := c.PostForm("ethAddress")
	role := c.PostForm("role")

	if username == "" || password == "" || role == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名、密码和角色为必填项"})
		return
	}

	var count int64
	db.Model(&User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名已存在"})
		return
	}

	var privateKeyHex string
	// If no ethAddress provided, generate a new wallet keypair automatically
	if ethAddress == "" {
		privateKey, err := crypto.GenerateKey()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "自动生成以太坊密钥对失败"})
			return
		}
		privateKeyBytes := crypto.FromECDSA(privateKey)
		privateKeyHex = hexutil.Encode(privateKeyBytes)[2:] // remove "0x"
		
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "解析公钥失败"})
			return
		}
		ethAddress = crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	}

	user := User{
		Username:   username,
		Password:   password,
		EthAddress: ethAddress,
		PrivateKey: privateKeyHex,
		Role:       role,
	}

	if err := db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建用户失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"message": "用户创建成功",
		"data": gin.H{
			"username":   username,
			"ethAddress": ethAddress,
			"generated":  privateKeyHex != "",
		},
	})
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")
	
	// Prevent deleting the main admin user
	var user User
	if err := db.First(&user, id).Error; err == nil {
		if user.Username == "admin" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "系统保护：不能删除系统内置管理员 admin 账号"})
			return
		}
	}

	if err := db.Delete(&User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "删除用户失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "用户删除成功"})
}

func updateProfile(c *gin.Context) {
	username := c.PostForm("username")
	newUsername := c.PostForm("newUsername")
	newEthAddress := c.PostForm("ethAddress")
	newPassword := c.PostForm("password")

	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "用户名缺失"})
		return
	}

	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "用户未找到"})
		return
	}

	// If a new username is specified and it has changed
	if newUsername != "" && newUsername != user.Username {
		// Verify new username is unique
		var count int64
		db.Model(&User{}).Where("username = ?", newUsername).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "该用户名已被占用"})
			return
		}
		user.Username = newUsername
	}

	if newEthAddress != "" {
		user.EthAddress = newEthAddress
	}
	if newPassword != "" {
		user.Password = newPassword
	}
	if realName, ok := c.GetPostForm("realName"); ok {
		user.RealName = realName
	}
	if phone, ok := c.GetPostForm("phone"); ok {
		user.Phone = phone
	}

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新个人信息失败"})
		return
	}

	// Generate a new JWT token so user's username is updated inside their token claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      user.EthAddress,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to generate updated token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"token":   tokenString,
		"data": gin.H{
			"username":   user.Username,
			"ethAddress": user.EthAddress,
			"role":       user.Role,
			"realName":   user.RealName,
			"phone":      user.Phone,
		},
	})
}

func main() {
	initDB()
	initNacos()

	r := gin.Default()

	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/login", login)
		auth.GET("/users", getUsers)
		auth.POST("/users", createUser)
		auth.DELETE("/users/:id", deleteUser)
		auth.POST("/profile/update", updateProfile)
	}

	log.Println("Auth Service started on :8081")
	r.Run(":8081")
}
