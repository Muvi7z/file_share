package auth

import "context"

func (s *Service) Logout(ctx context.Context, sessionId string) error {
	if sessionId == "" {
		return nil
	}
	return s.sessionRepository.DeleteSession(ctx, sessionId)
}
