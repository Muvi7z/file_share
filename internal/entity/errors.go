package entity

import "errors"

var (
	ErrorTokenNotFound = errors.New("token not found")
	ErrorForbidden     = errors.New("access denied")
	ErrorNoRowsFound   = errors.New("no rows found")
	ErrorBadRequest    = errors.New("incorrect fields")

	ErrorNotFoundFolder = errors.New("folder not found")
	ErrorGetFolders     = errors.New("error getting folders")
	ErrorGetFolder      = errors.New("error getting folder")
	ErrorUpdateFolder   = errors.New("error update folder")
	ErrorDeleteFolder   = errors.New("error delete folder")

	ErrorGetVideosEntries = errors.New("error getting video entries")

	ErrorCreateScanJob = errors.New("error create scan job")
	ErrorGetScanJob    = errors.New("error get scan job")
	ErrorNotFoundScan  = errors.New("scan job not found")

	ErrorNotFoundVideo  = errors.New("video not found")
	ErrorGetVideos      = errors.New("error get videos")
	ErrorCreateVideo    = errors.New("error create video")
	ErrorGetVideo       = errors.New("error get video")
	ErrorGetVideoStream = errors.New("error get video stream")
	ErrorUpdateVideo    = errors.New("error update video")
	ErrorDeleteVideo    = errors.New("error delete video")
	ErrorCreatePoster   = errors.New("error create poster")
	ErrorDeletePoster   = errors.New("error delete poster")

	ErrorGetHLS    = errors.New("error get hls")
	ErrorDeleteHLS = errors.New("error delete hls")

	ErrorNotFoundAudioTrack = errors.New("audio track not found")
	ErrorCreateAudioTrack   = errors.New("error create audio track")
	ErrorGetAudioTrack      = errors.New("error get audio track")
	ErrorGetAudioTracks     = errors.New("error get audio tracks")
	ErrorUpdateAudioTrack   = errors.New("error update audio track")
	ErrorDeleteAudioTrack   = errors.New("error delete audio track")

	ErrorGetFile    = errors.New("error get file")
	ErrorDeleteFile = errors.New("error delete file")
	ErrorUpdateFile = errors.New("error update file")
	ErrorGetFiles   = errors.New("error get file")
	ErrorCreateFile = errors.New("error create file")

	ErrorGetUser            = errors.New("error get user")
	ErrorLoginUser          = errors.New("error login user")
	ErrorAuthMe             = errors.New("error auth me")
	ErrorInvalidCredentials = errors.New("invalid credentials")

	ErrSessionNotFound = errors.New("cache not found")

	ErrorReportVideoCreate = errors.New("error report video create")
	ErrorReportVideoDelete = errors.New("error report video delete")
	ErrorReportVideoUpdate = errors.New("error report video update")
	ErrorReportVideoGet    = errors.New("error report video get")

	ClosePlayer = errors.New("close player")

	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")

	ErrorQRExpiredToken = errors.New("expired qrcode")
	ErrorQRNotFound     = errors.New("QR not found")
	ErrorQRNoApproved   = errors.New("QR no approved")
)

type ErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}
