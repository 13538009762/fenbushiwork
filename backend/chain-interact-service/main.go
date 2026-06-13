package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	_ "github.com/go-sql-driver/mysql"
	"github.com/segmentio/kafka-go"

	"fbs/chain-interact-service/contracts"
)

var (
	kafkaWriter *kafka.Writer
	kafkaReader *kafka.Reader
	ethClient   *ethclient.Client
	dbConn      *sql.DB

	// Ganache deterministic private keys
	privateKeys = map[string]string{
		"0x627306090abaB3A6e1400e9345bC60c78a8BEf57": "c87509a1c067bbde78beb793e6fa76530b6382a4c0241e5e4a9ec0a0f44dc0d3",
		"0xf17f52151EbEF6C7334FAD080c5704D77216b732": "ae6ae8e5ccbfb04590405997ee2d52d2b330726137b875053c36d94e974d162f",
		"0xC5fdf4076b8F3A5357c5E395ab970B5B54098Fef": "0dbbe8e4ae425a6d2687f1a7e3ba17bc98c673636790f1b8ad91193c05875ef1",
		"0x821aEa9a577a9b44299B9c15c88cf3087F3b5544": "c88b703fb08cbea894b6aeff5a544fb92e78a18e19814cd85da83b71f772aa6c",
		"0x0d1d4e623D10F9FBA5Db95830F7d3839406C6AF2": "388c684f0ba1ef5017716adb5d21a053ea8e90277d0868337519f97bede61418",
		"0x2932b7A2355D6fecc4b5c0B6BD44cC31df247a2e": "659cbb0e2411a44db63778987b1e22153c086a95eb6b18bdf89de078917abc63",
		"0x2191eF87E392377ec08E7c08Eb105Ef5448eCED5": "82d052c865f5763aad42add438569276c00d3d88a2d062d36b2bae914d58b8c8",
		"0x0F4F2Ac550A1b4e2280d04c21cEa7EBD822934b5": "aa3680d5d48a8283413f7a108367c7299ca73f553735860a87b08f39395618b7",
		"0x6330A553Fc93768F612722BB8c2eC78aC90B3bbc": "0f62d96d6675f32685bbdb8ac13cda7c23436f63efbb9d07700d8669ff12b7c4",
		"0x5AEDA56215b167893e80B4fE645BA6d5Bab767DE": "8d5366123cb560bb606379f90a0bfd4769eecc0557f1b362dcae9012b548b1e5",
	}

	adminAddress = "0x627306090abaB3A6e1400e9345bC60c78a8BEf57"
	
	votingContract *contracts.Voting
	contractAddr   common.Address
)

func initDB() {
	dsn := "root:123456@tcp(127.0.0.1:3307)/voting_dapp?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	for i := 0; i < 15; i++ {
		dbConn, err = sql.Open("mysql", dsn)
		if err == nil {
			err = dbConn.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Failed to connect database, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect database after retries: %v", err)
	}
	log.Println("Connected to database from Chain Interact Service.")
}

func initNacos() {
	url := "http://127.0.0.1:8848/nacos/v1/ns/instance?serviceName=chain-interact-service&ip=127.0.0.1&port=8083"
	var err error
	var resp *http.Response
	for i := 0; i < 15; i++ {
		resp, err = http.Post(url, "application/x-www-form-urlencoded", nil)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		log.Printf("Failed to register chain-interact-service to Nacos, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil || resp.StatusCode != 200 {
		log.Fatalf("Failed to register chain-interact-service to Nacos after retries: %v", err)
	}
	log.Println("Chain Interact Service registered to Nacos.")
}

func initKafka() {
	kafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP("127.0.0.1:9093"),
		Topic:    "block-mined-topic",
		Balancer: &kafka.LeastBytes{},
	}

	kafkaReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"127.0.0.1:9093"},
		Topic:   "create-proposal-topic", // Uses for all tx operations
		GroupID: "chain-interact-group",
	})
}

func initEth() {
	var err error
	for i := 0; i < 15; i++ {
		ethClient, err = ethclient.Dial("http://127.0.0.1:8545")
		if err == nil {
			break
		}
		log.Printf("Failed to connect to Ethereum client, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client after retries: %v", err)
	}
	log.Println("Connected to local Ganache network.")
	
	deployContract()
}

func getAuth(address string) *bind.TransactOpts {
	hexKey := privateKeys[address]
	if hexKey == "" {
		// Use lower/upper case matching
		for k, v := range privateKeys {
			if strings.ToLower(k) == strings.ToLower(address) {
				hexKey = v
				break
			}
		}
	}
	if hexKey == "" && dbConn != nil {
		var pk string
		err := dbConn.QueryRow("SELECT private_key FROM users WHERE LOWER(eth_address) = LOWER(?)", address).Scan(&pk)
		if err == nil && pk != "" {
			hexKey = pk
		}
	}
	if hexKey == "" {
		log.Printf("Private key not found for %s", address)
		return nil
	}
	
	privateKey, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		log.Fatal(err)
	}

	chainID, err := ethClient.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	
	// Add recommended gas options for Ganache
	auth.GasLimit = uint64(3000000) 
	auth.GasPrice, _ = ethClient.SuggestGasPrice(context.Background())

	return auth
}

func deployContract() {
	// Check if already deployed in this run
	if contractAddr.Hex() != "0x0000000000000000000000000000000000000000" {
		return
	}

	auth := getAuth(adminAddress)
	if auth == nil {
		log.Fatal("Could not get auth for admin")
	}

	address, tx, instance, err := contracts.DeployVoting(auth, ethClient)
	if err != nil {
		log.Fatalf("Failed to deploy new contract: %v", err)
	}

	log.Printf("Contract pending deploy: 0x%x", address)
	
	// Wait for mining
	time.Sleep(3 * time.Second)
	
	contractAddr = address
	votingContract = instance
	log.Printf("Contract successfully deployed to %s, Tx Hash: %s", contractAddr.Hex(), tx.Hash().Hex())
	
	// Save address to file for frontend to use if needed
	os.WriteFile("contract_address.txt", []byte(contractAddr.Hex()), 0644)
}

func pollBlocks() {
	var lastBlock uint64 = 0
	for {
		header, err := ethClient.HeaderByNumber(context.Background(), nil)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		currentBlock := header.Number.Uint64()
		if currentBlock > lastBlock {
			log.Printf("New block mined: %d", currentBlock)
			lastBlock = currentBlock

			err = kafkaWriter.WriteMessages(context.Background(),
				kafka.Message{
					Key:   []byte("block"),
					Value: []byte(fmt.Sprintf("%d", currentBlock)),
				},
			)
			if err != nil {
				log.Printf("Failed to write to Kafka: %v", err)
			}
		}
		time.Sleep(5 * time.Second)
	}
}

func consumeTransactions() {
	for {
		m, err := kafkaReader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading from Kafka: %v", err)
			continue
		}
		
		key := string(m.Key)
		val := string(m.Value)
		log.Printf("Received Kafka Msg -> Key: %s, Value: %s", key, val)
		
		if votingContract == nil {
			log.Println("Contract not ready yet.")
			continue
		}

		switch key {
		case "create":
			// id|title|description|deadlineTime
			parts := strings.Split(val, "|")
			if len(parts) == 4 {
				title := parts[1]
				desc := parts[2]
				deadlineTimestamp, _ := strconv.ParseInt(parts[3], 10, 64)
				
				auth := getAuth(adminAddress)
				tx, err := votingContract.CreateProposal(auth, title, desc, big.NewInt(deadlineTimestamp))
				if err != nil {
					log.Printf("Tx Error: %v", err)
				} else {
					log.Printf("CreateProposal Tx Sent! Hash: %s", tx.Hash().Hex())
				}
			}
		case "add-voter":
			address := val
			auth := getAuth(adminAddress)
			tx, err := votingContract.AddVoter(auth, common.HexToAddress(address))
			if err != nil {
				log.Printf("Tx Error: %v", err)
			} else {
				log.Printf("AddVoter Tx Sent! Hash: %s", tx.Hash().Hex())
			}
		case "remove-voter":
			address := val
			auth := getAuth(adminAddress)
			tx, err := votingContract.RemoveVoter(auth, common.HexToAddress(address))
			if err != nil {
				log.Printf("Tx Error: %v", err)
			} else {
				log.Printf("RemoveVoter Tx Sent! Hash: %s", tx.Hash().Hex())
			}
		case "vote":
			// voterAddress|proposalId|support
			parts := strings.Split(val, "|")
			if len(parts) == 3 {
				voter := parts[0]
				proposalId, _ := strconv.ParseInt(parts[1], 10, 64)
				support := parts[2] == "true"
				
				// Automatically fund voter address with gas money if needed
				fundAddressIfNeeded(voter)
				
				auth := getAuth(voter)
				if auth == nil {
					log.Printf("Cannot vote, unknown address: %s", voter)
					continue
				}
				
				tx, err := votingContract.Vote(auth, big.NewInt(proposalId), support)
				if err != nil {
					log.Printf("Tx Error: %v", err)
				} else {
					log.Printf("Vote Tx Sent! Hash: %s", tx.Hash().Hex())
				}
			}
		case "close":
			proposalId, err := strconv.ParseInt(val, 10, 64)
			if err == nil {
				auth := getAuth(adminAddress)
				tx, err := votingContract.CloseProposal(auth, big.NewInt(proposalId))
				if err != nil {
					log.Printf("Tx Error: %v", err)
				} else {
					log.Printf("CloseProposal Tx Sent! Hash: %s", tx.Hash().Hex())
				}
			}
		}
	}
}

func fundAddressIfNeeded(addressStr string) {
	toAddress := common.HexToAddress(addressStr)
	
	balance, err := ethClient.BalanceAt(context.Background(), toAddress, nil)
	if err != nil {
		log.Printf("Failed to get balance for %s: %v", addressStr, err)
		return
	}
	
	minBalance := big.NewInt(50000000000000000) // 0.05 ETH
	if balance.Cmp(minBalance) < 0 {
		log.Printf("Address %s has low balance (%s Wei). Funding 1 ETH from admin...", addressStr, balance.String())
		
		adminPrivateKeyHex := privateKeys[adminAddress]
		adminPrivateKey, err := crypto.HexToECDSA(adminPrivateKeyHex)
		if err != nil {
			log.Printf("Failed to parse admin private key: %v", err)
			return
		}
		
		nonce, err := ethClient.PendingNonceAt(context.Background(), common.HexToAddress(adminAddress))
		if err != nil {
			log.Printf("Failed to get nonce: %v", err)
			return
		}
		
		value := big.NewInt(1000000000000000000) // 1 ETH
		gasLimit := uint64(21000)
		gasPrice, err := ethClient.SuggestGasPrice(context.Background())
		if err != nil {
			log.Printf("Failed to suggest gas price: %v", err)
			return
		}
		
		tx := types.NewTx(&types.LegacyTx{
			Nonce:    nonce,
			To:       &toAddress,
			Value:    value,
			Gas:      gasLimit,
			GasPrice: gasPrice,
			Data:     nil,
		})
		
		chainID, err := ethClient.ChainID(context.Background())
		if err != nil {
			log.Printf("Failed to get chain ID: %v", err)
			return
		}
		
		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), adminPrivateKey)
		if err != nil {
			log.Printf("Failed to sign funding transaction: %v", err)
			return
		}
		
		err = ethClient.SendTransaction(context.Background(), signedTx)
		if err != nil {
			log.Printf("Failed to send funding transaction: %v", err)
			return
		}
		
		log.Printf("Funding transaction sent! Hash: %s", signedTx.Hash().Hex())
		time.Sleep(3 * time.Second)
	}
}

func main() {
	initDB()
	initNacos()
	initKafka()
	initEth()

	go pollBlocks()
	go consumeTransactions()

	log.Println("Chain Interact Service started on :8083")
	select {}
}
