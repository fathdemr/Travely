package config

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	Params         = viper.New()
	LocalIPAddress = GetOutboundIP()
	DB             *gorm.DB
	RedisClient    *redis.Client
)

func InitDB() error {
	fmt.Println("InitDB is starting")

	// Postgres DB Initializing
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		Params.GetString("db.live.host"),
		Params.GetString("db.live.port"),
		Params.GetString("db.live.user_name"),
		Params.GetString("db.live.password"),
		Params.GetString("db.live.db_name"),
	)

	if Params.GetString("environment") == "test" {
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			Params.GetString("db.test.host"),
			Params.GetString("db.test.port"),
			Params.GetString("db.test.user_name"),
			Params.GetString("db.test.password"),
			Params.GetString("db.test.db_name"),
		)
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return err
	} else {
		fmt.Println("DB Connected", dsn)
		// Get generic database object sql.DB to use its functions
		pgDB, _ := DB.DB()

		// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
		pgDB.SetMaxIdleConns(600)

		// SetMaxOpenConns sets the maximum number of open connections to the database.
		pgDB.SetMaxOpenConns(2000)

		// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
		pgDB.SetConnMaxLifetime(120 * time.Second)
		pgDB.SetConnMaxIdleTime(120 * time.Second)
	}

	// Redis Initializing
	if Params.GetString("environment") == "test" {
		testRediConf := redis.Options{
			Addr:         Params.GetString("redis.test.address") + ":" + Params.GetString("redis.test.port"),
			Password:     Params.GetString("redis.test.password"),
			DB:           Params.GetInt("redis.test.db"),
			DialTimeout:  3 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 5 * time.Second,
		}
		fmt.Printf("test redis conf %+v\n", testRediConf)
		RedisClient = redis.NewClient(&testRediConf)
		fmt.Println("connect to redis test")
	} else {
		RedisClient = redis.NewClient(&redis.Options{
			Addr:         Params.GetString("redis.live.address") + ":" + Params.GetString("redis.live.port"),
			Password:     Params.GetString("redis.live.password"),
			DB:           Params.GetInt("redis.live.db"),
			DialTimeout:  3 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 5 * time.Second,
		})
		fmt.Println("connect to redis live")
	}

	fmt.Println(LocalIPAddress)
	return nil
}

func GetOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		log.Printf("GetOutboundIP : %v", err)
	}

	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(conn)

	localAddr := conn.LocalAddr().String()
	idx := strings.Index(localAddr, ":")
	return localAddr[0:idx]
}

func InitConfigFile(configPath string) error {
	Params.AddConfigPath(configPath)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	if err := Params.ReadInConfig(); err != nil {
		return err
	} else {
		fmt.Println("Config file loaded")
	}
	return nil
}
