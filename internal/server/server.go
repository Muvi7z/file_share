package server

import (
	"context"
	"errors"
	"file_share/internal/deps"
	"file_share/internal/entity"
	"file_share/internal/handler/auth"
	"file_share/internal/handler/file"
	"file_share/internal/handler/folder"
	middleware "file_share/internal/handler/middlewares/auth"
	"file_share/internal/handler/report"
	"file_share/internal/handler/scan"
	videosHandler "file_share/internal/handler/videos"
	"file_share/internal/handler/ws"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	videosHandler  *videosHandler.Handler
	folderHandler  *folder.Handler
	authHandler    *auth.Handler
	scanHandler    *scan.Handler
	fileHandler    *file.Handler
	wsHandler      *ws.Handler
	logger         deps.Logger
	addr           string
	server         *http.Server
	authMiddleware *middleware.Middleware
	reportHandler  *report.Handler
}

func NewServer(
	videosHandler *videosHandler.Handler,
	folderHandler *folder.Handler,
	scanHandler *scan.Handler,
	logger deps.Logger,
	addr string,
	authHandler *auth.Handler,
	authMiddleware *middleware.Middleware,
	fileHandler *file.Handler,
	reportHandler *report.Handler,
	wsHandler *ws.Handler,
) *Server {
	s := &Server{
		videosHandler:  videosHandler,
		folderHandler:  folderHandler,
		scanHandler:    scanHandler,
		fileHandler:    fileHandler,
		logger:         logger,
		addr:           addr,
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
		reportHandler:  reportHandler,
		wsHandler:      wsHandler,
	}

	router := s.Register(gin.Default())

	s.server = &http.Server{
		Addr:    s.addr,
		Handler: router,
	}

	return s
}

func (s *Server) Run(ctx context.Context) {
	s.logger.Info(ctx, "server starting", "address", s.addr)

	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error(ctx, err)
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func LiberalCORS(c *gin.Context) {
	if origin := c.GetHeader("Origin"); origin != "" {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Credentials", "true")
	}
	c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	if c.Request.Method == http.MethodOptions {
		if reqHeaders := c.GetHeader("Access-Control-Request-Headers"); reqHeaders != "" {
			c.Header("Access-Control-Allow-Headers", reqHeaders)
		}
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}

func (s *Server) Register(router *gin.Engine) *gin.Engine {
	router.Use(LiberalCORS)
	//router.Use(s.authMiddleware.Apply)

	api := router.Group("/api")
	{
		api.GET("/health")

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/login", s.authHandler.Login)
			authGroup.POST("/register", s.authHandler.Register)
			authGroup.POST("/refresh", s.authHandler.Refresh)
			authGroup.POST("/logout", s.authHandler.Logout)
			authGroup.POST("/me", s.authMiddleware.Apply(entity.RoleUser, entity.RoleAdmin), s.authHandler.Me)

			qrGroup := authGroup.Group("/qr")
			{
				qrGroup.POST("/start", s.authHandler.Start)
				qrGroup.POST("/poll", s.authHandler.Poll)
				qrGroup.POST("/approve", s.authMiddleware.Apply(entity.RoleUser, entity.RoleAdmin), s.authHandler.Approve)
			}
		}

		videos := api.Group("/videos")
		{
			videos.GET("/", s.authMiddleware.Apply(entity.RoleViewer, entity.RoleUser, entity.RoleAdmin), s.videosHandler.GetAll)
			videos.GET("/:videoId", s.videosHandler.GetVideo)
			videos.DELETE("/:id", s.videosHandler.DeleteVideo)
			videos.GET("/:videoId/stream", s.videosHandler.Stream)
			videos.HEAD("/:videoId/stream", s.videosHandler.Stream)
			videos.GET("/:videoId/audio", s.videosHandler.GetVideoAudioTracks)
			videos.GET("/:videoId/hls/:fileName", s.videosHandler.GetHLSVideo)
			videos.GET("/:videoId/audio/:audioId/hls/:fileName", s.videosHandler.GetHLSAudio)
			videos.GET("/:videoId/poster", s.videosHandler.GetPoster)
			videos.PUT("/:videoId/poster", s.authMiddleware.Apply(entity.RoleAdmin), s.videosHandler.UpdatePoster)
			videos.POST("/reports", s.reportHandler.Create)
			videos.PATCH("/reports", s.authMiddleware.Apply(entity.RoleAdmin), s.reportHandler.Update)

		}

		files := api.Group("/files")
		{
			files.GET("/:id/download", s.fileHandler.Download)
			files.HEAD("/:id/download", s.fileHandler.Download)
			files.DELETE("/:id", s.fileHandler.DeleteFile)
		}

		folders := api.Group("/folders")
		{
			folders.GET("/", s.authMiddleware.Apply(entity.RoleViewer, entity.RoleUser, entity.RoleAdmin), s.folderHandler.GetAll)
			folders.POST("/", s.authMiddleware.Apply(entity.RoleAdmin), s.folderHandler.CreateRootFolder)
			folders.GET("/:folderId", s.folderHandler.GetFolder)
			folders.GET("/root/entries", s.authMiddleware.Apply(entity.RoleUser, entity.RoleAdmin), s.folderHandler.GetRootFolderEntries)
			folders.PATCH("/:folderId", s.authMiddleware.Apply(entity.RoleAdmin), s.folderHandler.UpdateFolder)
			folders.DELETE("/:folderId", s.authMiddleware.Apply(entity.RoleAdmin), s.folderHandler.DeleteFolder)
			folders.GET("/:folderId/entries", s.folderHandler.GetFoldersEntries)
			folders.GET("/:folderId/rescan", s.authMiddleware.Apply(entity.RoleAdmin), s.folderHandler.FolderRescan)
		}

		api.GET("/ws", s.wsHandler.Connect)

		tv := api.Group("/tv")
		{
			tv.POST("/open", s.wsHandler.OpenOnTV)
			tv.POST("/play/now", s.wsHandler.TvNowPlaying)
		}

		api.GET("/scan-jobs/:jobId", s.scanHandler.GetScanJob)
	}

	return router
}
