package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"file_share/internal/entity"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Service) CreateQR(ctx context.Context, device entity.Device) (entity.QRSession, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		s.logger.Error(ctx, err, "failed to generate QRSession")
		return entity.QRSession{}, errors.New("failed to generate QRSession")
	}

	code := n.Int64()

	baseURL := strings.TrimRight(strings.TrimSpace(s.hostFront), "/")
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}

	qr := entity.QRSession{
		DeviceId:   device.Id,
		DeviceName: device.Name,
		Code:       code,
		DeviceCode: uuid.New().String(),
		ApproveUrl: fmt.Sprintf("%s/?tvAuth=%v", baseURL, code),
		ExpiresAt:  time.Now().UTC().Add(3 * time.Minute),
		Status:     entity.QRStatusPending,
	}

	err = s.QRRepository.Create(ctx, qr)
	if err != nil {
		s.logger.Error(ctx, err, "failed to save QRSession")
		return entity.QRSession{}, errors.New("failed to save QRSession")
	}

	return qr, nil
}

func (s *Service) PollQR(ctx context.Context, deviceCode string) (entity.QRPollResult, error) {
	qr, err := s.QRRepository.PollOrConsume(ctx, deviceCode)
	if err != nil {
		s.logger.Error(ctx, err, "failed to get QRSession")
		return entity.QRPollResult{}, errors.New("failed to get QRSession")
	}

	qrPoll := entity.QRPollResult{
		Status: qr.Status,
	}

	if qr.Status == entity.QRStatusApproved {
		qrPoll.Status = entity.QRStatusApproved

		findUser, err := s.userRepository.GetUserById(ctx, qr.UserId)
		if err != nil {
			s.logger.Error(ctx, err)
			return entity.QRPollResult{}, entity.ErrorInvalidCredentials
		}

		id := uuid.New().String()
		secret := generateSecret()
		token := hashSecret(secret)

		session := entity.Session{
			Id:        id,
			Token:     token,
			Login:     findUser.Login,
			Role:      findUser.Role,
			ExpiresAt: time.Now().Add(s.cacheTTL),
		}

		err = s.sessionRepository.SetSession(ctx, id, session, s.cacheTTL)
		if err != nil {
			s.logger.Error(ctx, err)
			return entity.QRPollResult{}, entity.ErrorInvalidCredentials
		}

		generateToken, err := s.tokenService.GenerateToken(findUser.Id, findUser.Role, id)
		if err != nil {
			return entity.QRPollResult{}, entity.ErrorInvalidCredentials
		}

		qrPoll.LoginResponse = entity.LoginResponse{
			Token: entity.Token{
				AccessToken:  generateToken,
				RefreshToken: buildRefreshToken(id, secret),
			},
			User: entity.MeUser{
				UserId: findUser.Id,
				Login:  findUser.Login,
				Role:   findUser.Role,
			},
		}
	}

	return qrPoll, nil
}

func (s *Service) Approve(ctx context.Context, Code int64, userId string) error {
	user, err := s.userRepository.GetUserById(ctx, userId)
	if err != nil {
		s.logger.Error(ctx, err, "failed to get user")
		return errors.New("failed to get user")
	}

	err = s.QRRepository.Approve(ctx, Code, user.Id)
	if err != nil {
		s.logger.Error(ctx, err, "failed to approve QRSession")
		return errors.New("failed to approve QRSession")
	}

	return nil
}
