package config

import (
    "os"
    "strconv"
    "gopkg.in/yaml.v3"
)

type Config struct {
    Env               string `yaml:"env"`
    Port              int    `yaml:"port"`
    MySQLHost         string `yaml:"mysqlHost"`
    MySQLPort         int    `yaml:"mysqlPort"`
    MySQLUser         string `yaml:"mysqlUser"`
    MySQLPassword     string `yaml:"mysqlPassword"`
    MySQLDB           string `yaml:"mysqlDB"`
    RedisAddr         string `yaml:"redisAddr"`
    RedisPassword     string `yaml:"redisPassword"`
    RedisDB           int    `yaml:"redisDB"`
    SessionTTLHours   int    `yaml:"sessionTTLHours"`
    RateLoginPerMin   int    `yaml:"rateLoginPerMin"`
    RateDefaultPerMin int    `yaml:"rateDefaultPerMin"`
    // Bot/Webhook
    BotSecret         string `yaml:"botSecret"`
    BotStream         string `yaml:"botStream"`
    OutboxStream      string `yaml:"outboxStream"`
    // Battle
    BattleShardCount  int    `yaml:"battleShardCount"`
    // Worker
    WorkerEnabled     bool   `yaml:"workerEnabled"`
}

func defaults() *Config {
    return &Config{
        Env:               "development",
        Port:              8080,
        MySQLHost:         "localhost",
        MySQLPort:         3306,
        MySQLUser:         "root",
        MySQLPassword:     "",
        MySQLDB:           "game",
        RedisAddr:         "127.0.0.1:6379",
        RedisPassword:     "",
        RedisDB:           0,
        SessionTTLHours:   24,
        RateLoginPerMin:   5,
        RateDefaultPerMin: 60,
        BotSecret:         "changeme",
        BotStream:         "bot-commands",
        OutboxStream:      "bot-outbox",
        BattleShardCount:  4,
        WorkerEnabled:     true,
    }
}

func getenv(key string) (string, bool) {
    v := os.Getenv(key)
    if v == "" { return "", false }
    return v, true
}

func getint(key string) (int, bool) {
    if v, ok := getenv(key); ok {
        if n, err := strconv.Atoi(v); err == nil {
            return n, true
        }
    }
    return 0, false
}

// Load loads configuration using the following precedence:
// 1) YAML file (CONFIG_FILE path, default ./config.yaml)
// 2) Environment variables (override keys if set)
// 3) Built-in defaults for anything missing
func Load() *Config {
    cfg := defaults()
    path := os.Getenv("CONFIG_FILE")
    if path == "" {
        // prefer configs/config.yaml if present
        if _, err := os.Stat("configs/config.yaml"); err == nil {
            path = "configs/config.yaml"
        } else {
            path = "config.yaml"
        }
    }
    if b, err := os.ReadFile(path); err == nil {
        _ = yaml.Unmarshal(b, cfg)
    }
    // env overrides (if set)
    if v, ok := getenv("APP_ENV"); ok { cfg.Env = v }
    if n, ok := getint("APP_PORT"); ok { cfg.Port = n }
    if v, ok := getenv("MYSQL_HOST"); ok { cfg.MySQLHost = v }
    if n, ok := getint("MYSQL_PORT"); ok { cfg.MySQLPort = n }
    if v, ok := getenv("MYSQL_USER"); ok { cfg.MySQLUser = v }
    if v, ok := getenv("MYSQL_PASSWORD"); ok { cfg.MySQLPassword = v }
    if v, ok := getenv("MYSQL_DB"); ok { cfg.MySQLDB = v }
    if v, ok := getenv("REDIS_ADDR"); ok { cfg.RedisAddr = v }
    if v, ok := getenv("REDIS_PASSWORD"); ok { cfg.RedisPassword = v }
    if n, ok := getint("REDIS_DB"); ok { cfg.RedisDB = n }
    if n, ok := getint("SESSION_TTL_HOURS"); ok { cfg.SessionTTLHours = n }
    if n, ok := getint("RATE_LOGIN_LIMIT_PER_MIN"); ok { cfg.RateLoginPerMin = n }
    if n, ok := getint("RATE_DEFAULT_LIMIT_PER_MIN"); ok { cfg.RateDefaultPerMin = n }
    if v, ok := getenv("BOT_SECRET"); ok { cfg.BotSecret = v }
    if v, ok := getenv("BOT_STREAM"); ok { cfg.BotStream = v }
    if v, ok := getenv("OUTBOX_STREAM"); ok { cfg.OutboxStream = v }
    if n, ok := getint("BATTLE_SHARDS"); ok { cfg.BattleShardCount = n }
    if v, ok := getenv("WORKER_ENABLED"); ok { cfg.WorkerEnabled = v == "1" || v == "true" }
    return cfg
}
