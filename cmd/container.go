package cmd

import (
	"context"
	"file_share/internal/cache"
	redis2 "file_share/internal/cache/redis"
	"file_share/internal/generator"
	auth2 "file_share/internal/handler/auth"
	file2 "file_share/internal/handler/file"
	folder2 "file_share/internal/handler/folder"
	middleware "file_share/internal/handler/middlewares/auth"
	report2 "file_share/internal/handler/report"
	scan2 "file_share/internal/handler/scan"
	"file_share/internal/handler/videos"
	ws2 "file_share/internal/handler/ws"
	"file_share/internal/infrastructure/ffmpeg"
	fsnotify2 "file_share/internal/infrastructure/fsnotify"
	"file_share/internal/infrastructure/jwt"
	"file_share/internal/infrastructure/ws"
	"file_share/internal/repository"
	cacheRepo "file_share/internal/repository/cache"
	"file_share/internal/repository/memory"
	"file_share/internal/server"
	"file_share/internal/service/audioTrack"
	"file_share/internal/service/auth"
	"file_share/internal/service/file"
	"file_share/internal/service/folder"
	"file_share/internal/service/playback"
	"file_share/internal/service/report"
	"file_share/internal/service/scan"
	"file_share/internal/service/tv"
	"file_share/internal/service/video"
	"file_share/internal/service/videoFixer"
	"file_share/internal/storage"
	"file_share/migrations"
	"file_share/pkg/logger"
	"fmt"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/gomodule/redigo/redis"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type Container struct {
	configuration *configuration

	repository        *repository.Repository
	sessionRepository *cacheRepo.Repository

	folderService     *folder.Service
	videoService      *video.Service
	scanService       *scan.Scan
	videoFixService   *videoFixer.VideoFixer
	tokenProvider     *jwt.Token
	authService       *auth.Service
	fileService       *file.Service
	reportService     *report.Service
	audioTrackService *audioTrack.Service
	playbackService   *playback.Service
	tvService         *tv.Service

	reportHandler  *report2.Handler
	folderHandler  *folder2.Handler
	videoHandler   *videos.Handler
	filesHandler   *file2.Handler
	scanHandler    *scan2.Handler
	authHandler    *auth2.Handler
	wsHandler      *ws2.Handler
	authMiddleware *middleware.Middleware

	hub            *ws.Hub
	mediaProcessor *ffmpeg.FFMPEG
	fsWatcher      *fsnotify.Watcher
	fsNotify       *fsnotify2.FSNotify
	fileStorage    *storage.Storage
	QRRepository   *memory.QR

	posterGenerator *generator.PosterGenerator

	server *server.Server

	tempDir string

	redisPool   *redis.Pool
	redisClient cache.RedisClient

	ctx               context.Context
	db                *sqlx.DB
	postgresContainer *postgres.PostgresContainer
	migrator          *migrations.Migrator
	logger            *logger.Logger
}

func Init() (*Container, func(), error) {
	c := &Container{}

	config, err := newFromEnv()
	if err != nil {
		return nil, nil, fmt.Errorf("error to load configuration: %w", err)
	}

	c.configuration = config
	c.ctx = context.Background()
	c.logger = logger.New()

	c.fsWatcher, err = fsnotify.NewWatcher()
	if err != nil {
		return nil, nil, fmt.Errorf("error to initialize file system watcher: %w", err)
	}

	c.db, err = NewSqlxConn(c.configuration.GetPostgresConfiguration())
	if err != nil {
		return nil, nil, fmt.Errorf("error to connect to database: %w", err)
	}

	c.tempDir = c.configuration.GetPosterDir()

	scanDuration := time.Second * 5

	scanService := c.GetScanService()
	scanService.StartProcessScan(c.ctx, scanDuration)

	err = scanService.StartAutoScan(c.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("error to start auto-scan: %w", err)
	}

	closer := func() {
		if err = c.fsWatcher.Close(); err != nil {
			c.logger.Error(c.ctx, fmt.Errorf("failed to close fsnotify: %w", err))
		}
		if err = c.db.Close(); err != nil {
			c.logger.Error(c.ctx, fmt.Errorf("failed to close database: %w", err))
		}
	}

	return c, closer, nil
}

func (c *Container) GetServerAddress() string {
	return c.configuration.GetServerConfiguration().GetAddress()
}

func (c *Container) GetFrontAddress() string {
	return c.configuration.GetFrontConfiguration().GetAddress()
}

func (c *Container) GetFrontBaseURL() string {
	return c.configuration.GetFrontConfiguration().GetBaseURL()
}

func (c *Container) GetPostgresConnectionString() string {
	return c.configuration.GetPostgresConfiguration().GetConnectionString()
}

func (c *Container) GetContext() context.Context {
	return c.ctx
}

func (c *Container) GetDB() *sqlx.DB {
	return c.db
}

func (c *Container) GetLogger() *logger.Logger {
	return c.logger
}

func (c *Container) GetMigrator() *migrations.Migrator {
	if c.migrator == nil {
		c.migrator = migrations.NewMigrator(c.configuration.GetPostgresConfiguration().GetConnectionString())
	}

	return c.migrator
}

func (c *Container) GetTokenService() *jwt.Token {
	if c.tokenProvider == nil {
		bytes := []byte(c.configuration.GetJWTSecret())
		ttl := c.configuration.GetJWTTtl()
		c.tokenProvider = jwt.NewToken(bytes, ttl)
	}
	return c.tokenProvider
}

func (c *Container) GetRepository() *repository.Repository {
	if c.repository == nil {
		c.repository = repository.NewRepository(c.db)
	}

	return c.repository
}

func (c *Container) GetAuthService() *auth.Service {
	if c.authService == nil {
		c.authService = auth.NewService(
			c.GetRepository(),
			c.GetTokenService(),
			c.GetSessionRepository(),
			c.GetQRRepository(),
			c.configuration.redisConfiguration.GetCacheTTL(),
			c.GetLogger(),
			c.GetFrontBaseURL(),
		)
	}

	return c.authService
}

func (c *Container) GetQRRepository() *memory.QR {
	if c.QRRepository == nil {
		c.QRRepository = memory.NewQR()
	}

	return c.QRRepository
}

func (c *Container) GetFileStorage() *storage.Storage {
	if c.fileStorage == nil {
		c.fileStorage = storage.New(
			c.tempDir,
		)
	}

	return c.fileStorage
}

func (c *Container) GetFolderService() *folder.Service {
	if c.folderService == nil {
		c.folderService = folder.NewService(
			c.GetRepository(),
			c.GetLogger(),
			c.GetRepository(),
			c.GetRepository(),
		)
	}

	return c.folderService
}

func (c *Container) GetPosterGenerator() *generator.PosterGenerator {
	if c.posterGenerator == nil {
		c.posterGenerator = generator.NewPosterGenerator(c.tempDir)
	}

	return c.posterGenerator
}

func (c *Container) GetVideoService() *video.Service {
	if c.videoService == nil {
		c.videoService = video.NewService(
			c.GetRepository(),
			c.GetFileStorage(),
			c.GetPosterGenerator(),
			c.GetLogger(),
			c.tempDir,
			c.GetPlaybackService(),
			c.GetAudioTrackService(),
		)
	}

	return c.videoService
}

func (c *Container) GetFileService() *file.Service {
	if c.fileService == nil {
		c.fileService = file.NewService(
			c.GetLogger(),
			c.GetRepository(),
		)
	}

	return c.fileService
}

func (c *Container) GetAudioTrackService() *audioTrack.Service {
	if c.audioTrackService == nil {
		c.audioTrackService = audioTrack.NewService(
			c.GetLogger(),
			c.GetRepository(),
		)
	}

	return c.audioTrackService
}

func (c *Container) GetPlaybackService() *playback.Service {
	if c.playbackService == nil {
		c.playbackService = playback.NewService(
			c.GetMediaProcessor(),
			c.GetAudioTrackService(),
			c.GetFileStorage(),
			c.configuration.GetWorkDir(),
		)
	}
	return c.playbackService
}

func (c *Container) GetScanService() *scan.Scan {
	if c.scanService == nil {
		c.scanService = scan.New(
			c.GetLogger(),
			c.GetRepository(),
			c.GetRepository(),
			c.GetPosterGenerator(),
			c.GetPlaybackService(),
			c.GetFSNotify(),
			c.GetHub(),
		)
	}

	return c.scanService
}

func (c *Container) GetTVService() *tv.Service {
	if c.tvService == nil {
		c.tvService = tv.NewService(
			c.GetLogger(),
			c.GetHub(),
			c.GetVideoService(),
		)
	}

	return c.tvService
}

func (c *Container) GetMediaProcessor() *ffmpeg.FFMPEG {
	if c.mediaProcessor == nil {
		c.mediaProcessor = ffmpeg.NewFFMPEG(
			c.configuration.GetWorkDir(),
		)
	}
	return c.mediaProcessor
}

func (c *Container) GetFSNotify() *fsnotify2.FSNotify {
	if c.fsNotify == nil {
		c.fsNotify = fsnotify2.New(
			c.fsWatcher,
		)
	}

	return c.fsNotify
}

func (c *Container) GetVideoFixer() *videoFixer.VideoFixer {
	if c.videoFixService == nil {
		c.videoFixService = videoFixer.New(
			c.GetLogger(),
			c.GetRepository(),
		)
	}

	return c.videoFixService
}

func (c *Container) GetReportVideoService() *report.Service {
	if c.reportService == nil {
		c.reportService = report.NewService(
			c.GetLogger(),
			c.GetRepository(),
			c.GetRepository(),
		)
	}

	return c.reportService
}

func (c *Container) GetReportVideoHandler() *report2.Handler {
	if c.reportHandler == nil {
		c.reportHandler = report2.NewHandler(
			c.GetReportVideoService(),
			c.GetLogger(),
		)
	}

	return c.reportHandler
}

func (c *Container) GetVideoHandler() *videos.Handler {
	if c.videoHandler == nil {
		c.videoHandler = videos.NewHandler(
			c.GetVideoService(),
			c.GetPlaybackService(),
			c.GetAudioTrackService(),
			c.GetLogger(),
		)
	}

	return c.videoHandler
}

func (c *Container) GetFileHandler() *file2.Handler {
	if c.filesHandler == nil {
		c.filesHandler = file2.NewHandler(
			c.GetFileService(),
			c.GetLogger(),
		)
	}

	return c.filesHandler
}

func (c *Container) GetScanHandler() *scan2.Handler {
	if c.scanHandler == nil {
		c.scanHandler = scan2.NewHandler(
			c.GetScanService(),
			c.GetLogger(),
		)
	}

	return c.scanHandler
}

func (c *Container) GetFolderHandler() *folder2.Handler {
	if c.folderHandler == nil {
		c.folderHandler = folder2.NewHandler(
			c.GetFolderService(),
			c.GetVideoService(),
			c.GetScanService(),
			c.GetLogger(),
			c.GetFileService(),
		)
	}

	return c.folderHandler
}

func (c *Container) GetAuthHandler() *auth2.Handler {
	if c.authHandler == nil {
		c.authHandler = auth2.NewHandler(
			c.GetAuthService(),
			c.GetLogger(),
			false,
			c.GetAuthService(),
			c.configuration.GetJWTTtl(),
			c.configuration.redisConfiguration.GetCacheTTL(),
		)
	}

	return c.authHandler
}

func (c *Container) GetWSHandler() *ws2.Handler {
	if c.wsHandler == nil {
		c.wsHandler = ws2.NewHandler(
			c.GetLogger(),
			c.GetHub(),
			c.GetTVService(),
		)
	}

	return c.wsHandler
}

func (c *Container) GetAuthMiddleware() *middleware.Middleware {
	if c.authMiddleware == nil {
		c.authMiddleware = middleware.NewMiddleware(
			c.GetLogger(),
			c.GetAuthService(),
		)
	}

	return c.authMiddleware
}

func (c *Container) GetHub() *ws.Hub {
	if c.hub == nil {
		c.hub = ws.NewHub()
	}

	return c.hub
}

func (c *Container) GetServer() *server.Server {
	if c.server == nil {

		c.server = server.NewServer(
			c.GetVideoHandler(),
			c.GetFolderHandler(),
			c.GetScanHandler(),
			c.GetLogger(),
			c.GetServerAddress(),
			c.GetAuthHandler(),
			c.GetAuthMiddleware(),
			c.GetFileHandler(),
			c.GetReportVideoHandler(),
			c.GetWSHandler(),
		)
	}

	return c.server
}

func (c *Container) GetSessionRepository() *cacheRepo.Repository {
	if c.sessionRepository == nil {
		c.sessionRepository = cacheRepo.NewRepository(
			c.GetRedisClient(),
		)
	}
	return c.sessionRepository
}

func (c *Container) GetRedisClient() cache.RedisClient {
	if c.redisClient == nil {
		c.redisClient = redis2.NewClient(
			c.GetRedisPool(),
			c.GetLogger(),
			c.configuration.redisConfiguration.GetConnectionTimeout(),
		)
	}

	return c.redisClient
}

func (c *Container) GetRedisPool() *redis.Pool {
	if c.redisPool == nil {
		c.redisPool = &redis.Pool{
			DialContext: func(ctx context.Context) (redis.Conn, error) {
				return redis.DialContext(ctx, "tcp", c.configuration.redisConfiguration.GetAddress())
			},
		}
	}

	return c.redisPool
}
