package cmd

import (
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	envPostgresDB                 = "POSTGRES_DB"
	envPostgresHost               = "POSTGRES_HOST"
	envPostgresPort               = "POSTGRES_PORT"
	envPostgresUser               = "POSTGRES_USER"
	envPostgresPassword           = "POSTGRES_PASSWORD"
	envPostgresSslMode            = "POSTGRES_SSL_MODE"
	envPostgresMaxIdleConnections = "POSTGRES_MAX_IDLE_CONNECTIONS"
	envPostgresMaxOpenConnections = "POSTGRES_MAX_OPEN_CONNECTIONS"

	envExternalRedisPort      = "EXTERNAL_REDIS_PORT"
	envExternalRedisHost      = "EXTERNAL_REDIS_HOST"
	envRedisConnectionTimeout = "REDIS_CONNECTION_TIMEOUT"
	envRedisCacheTTL          = "REDIS_CACHE_TTL"

	envServerHost = "SERVER_HOST"
	envServerPort = "SERVER_PORT"
	envFrontHost  = "FRONT_HOST"
	envFrontPort  = "FRONT_PORT"
	envPosterDir  = "POSTER_DIR"
	envWorkDir    = "WORK_DIR"

	envJWTSecret            = "JWT_SECRET"
	envJWTTtl               = "JWT_TTL"
	envDefaultAdminLogin    = "DEFAULT_ADMIN_LOGIN"
	envDefaultAdminPassword = "DEFAULT_ADMIN_PASSWORD"
)

func newFromEnv() (*configuration, error) {
	c := &configuration{}

	pc := &postgresConfiguration{}

	rc := &redisConfiguration{}

	var err error
	pc.user, err = getStringFromEnv(envPostgresUser)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres user: %s", err)
	}

	pc.host, err = getStringFromEnv(envPostgresHost)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres host: %s", err)
	}

	pc.port = getStringFromEnvOrDefault(envPostgresPort, "5432")

	rc.port = getStringFromEnvOrDefault(envExternalRedisPort, "6379")
	rc.host = getStringFromEnvOrDefault(envExternalRedisHost, "localhost")
	rc.connectionTimeout, err = getDurationFromEnvOrDefault(envRedisConnectionTimeout, time.Second*10)
	if err != nil {
		return nil, fmt.Errorf("error getting redis connection timeout: %s", err)
	}
	rc.cacheTTL, err = getDurationFromEnvOrDefault(envRedisCacheTTL, time.Hour*24)
	if err != nil {
		return nil, fmt.Errorf("error getting redis connection timeout: %s", err)
	}

	pc.password, err = getStringFromEnv(envPostgresPassword)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres password: %s", err)
	}
	c.posterDir, err = getStringFromEnv(envPosterDir)
	if err != nil {
		return nil, fmt.Errorf("error getting poster dir: %s", err)
	}
	c.workDir, err = getStringFromEnv(envWorkDir)
	if err != nil {
		return nil, fmt.Errorf("error getting work dir: %s", err)
	}

	pc.sslmode = getStringFromEnvOrDefault(envPostgresSslMode, "disable")

	pc.db, err = getStringFromEnv(envPostgresDB)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres db: %s", err)
	}

	pc.maxIdleConnections, err = getIntValueFromEnv(envPostgresMaxIdleConnections, 10)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres max idle connections: %s", err)
	}

	pc.maxOpenConnections, err = getIntValueFromEnv(envPostgresMaxOpenConnections, 10)
	if err != nil {
		return nil, fmt.Errorf("error getting postgres max open connections: %s", err)
	}

	c.postgresConfiguration = pc

	sc := &serverConfiguration{}

	sc.host = getStringFromEnvOrDefault(envServerHost, "localhost")

	sc.port, err = getIntValueFromEnv(envServerPort, 5544)
	if err != nil {
		return nil, fmt.Errorf("error getting server port: %s", err)
	}

	c.serverConfiguration = sc

	fc := &frontConfiguration{}
	fc.host = getStringFromEnvOrDefault(envFrontHost, "localhost")
	fc.port, err = getIntValueFromEnv(envFrontPort, 8080)
	if err != nil {
		return nil, fmt.Errorf("error getting front port: %s", err)
	}

	c.frontConfiguration = fc

	c.redisConfiguration = rc

	c.jwtSecret = getStringFromEnvOrDefault(envJWTSecret, "default-secret-key-change-me")
	c.jwtTTL, err = getDurationFromEnvOrDefault(envJWTTtl, time.Minute*15)
	if err != nil {
		return nil, fmt.Errorf("error getting jwt ttl: %s", err)
	}
	c.defaultAdminLogin = getStringFromEnvOrDefault(envDefaultAdminLogin, "admin")
	c.defaultAdminPassword = getStringFromEnvOrDefault(envDefaultAdminPassword, "admin")

	return c, nil
}

type configuration struct {
	postgresConfiguration *postgresConfiguration
	serverConfiguration   *serverConfiguration
	frontConfiguration    *frontConfiguration
	redisConfiguration    *redisConfiguration
	posterDir             string
	workDir               string
	jwtSecret             string
	jwtTTL                time.Duration
	defaultAdminLogin     string
	defaultAdminPassword  string
}

type redisConfiguration struct {
	host              string
	port              string
	connectionTimeout time.Duration
	cacheTTL          time.Duration
}

type postgresConfiguration struct {
	db                 string
	host               string
	port               string
	user               string
	password           string
	sslmode            string
	maxOpenConnections int64
	maxIdleConnections int64
}

type serverConfiguration struct {
	host string
	port int64
}

type frontConfiguration struct {
	host string
	port int64
}

func (c *configuration) GetPostgresConfiguration() *postgresConfiguration {
	return c.postgresConfiguration
}
func (c *configuration) GetPosterDir() string {
	return c.posterDir
}

func (c *configuration) GetWorkDir() string {
	return c.workDir
}

func (pc *postgresConfiguration) GetConnectionString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", pc.user, pc.password, pc.host, pc.port, pc.db, pc.sslmode)
}

func (rc *redisConfiguration) GetAddress() string {
	return net.JoinHostPort(rc.host, rc.port)
}

func (rc *redisConfiguration) GetConnectionTimeout() time.Duration {
	return rc.connectionTimeout
}

func (rc *redisConfiguration) GetCacheTTL() time.Duration {
	return rc.cacheTTL
}

func (pc *postgresConfiguration) GetMaxIdleConns() int {
	return int(pc.maxIdleConnections)
}

func (pc *postgresConfiguration) GetMaxOpenConns() int {
	return int(pc.maxOpenConnections)
}

func (c *configuration) GetServerConfiguration() *serverConfiguration {
	return c.serverConfiguration
}

func (sc *serverConfiguration) GetHost() string {
	return sc.host
}

func (sc *serverConfiguration) GetAddress() string {
	return fmt.Sprintf("%s:%d", sc.host, sc.port)
}

func (c *configuration) GetFrontConfiguration() *frontConfiguration {
	return c.frontConfiguration
}

func (fc *frontConfiguration) GetHost() string {
	return fc.host
}

func (fc *frontConfiguration) GetPort() int64 {
	return fc.port
}

func (fc *frontConfiguration) GetAddress() string {
	host := strings.TrimRight(strings.TrimSpace(fc.host), "/")
	if fc.port <= 0 || fc.port == 80 {
		return host
	}
	return fmt.Sprintf("%s:%d", host, fc.port)
}

func (fc *frontConfiguration) GetBaseURL() string {
	host := strings.TrimRight(strings.TrimSpace(fc.host), "/")
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		if fc.port <= 0 || fc.port == 80 || fc.port == 443 {
			return host
		}
		return fmt.Sprintf("%s:%d", host, fc.port)
	}
	if fc.port == 443 {
		return fmt.Sprintf("https://%s", host)
	}
	if fc.port <= 0 || fc.port == 80 {
		return fmt.Sprintf("http://%s", host)
	}
	return fmt.Sprintf("http://%s:%d", host, fc.port)
}

func (c *configuration) GetJWTSecret() string {
	return c.jwtSecret
}

func (c *configuration) GetJWTTtl() time.Duration {
	return c.jwtTTL
}

func (c *configuration) GetDefaultAdminLogin() string {
	return c.defaultAdminLogin
}

func (c *configuration) GetDefaultAdminPassword() string {
	return c.defaultAdminPassword
}
