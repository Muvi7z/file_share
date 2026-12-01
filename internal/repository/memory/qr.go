package memory

import (
	"context"
	"file_share/internal/entity"
	"sync"
	"time"
)

type QR struct {
	list             map[int64]*entity.QRSession
	listByDeviceCode map[string]*entity.QRSession
	mutex            sync.RWMutex
}

func NewQR() *QR {
	return &QR{
		list:             make(map[int64]*entity.QRSession),
		listByDeviceCode: make(map[string]*entity.QRSession),
		mutex:            sync.RWMutex{},
	}
}

func (qr *QR) validateQR(value *entity.QRSession) error {
	if time.Now().UTC().After(value.ExpiresAt) {
		return entity.ErrorQRExpiredToken
	}

	return nil
}

func (qr *QR) Create(_ context.Context, value entity.QRSession) error {
	qr.mutex.Lock()
	defer qr.mutex.Unlock()

	err := qr.validateQR(&value)
	if err != nil {
		return err
	}

	qr.list[value.Code] = &value
	qr.listByDeviceCode[value.DeviceCode] = &value
	return nil
}

func (qr *QR) GetByCode(ctx context.Context, key int64) (entity.QRSession, error) {
	qr.mutex.Lock()
	defer qr.mutex.Unlock()
	val, ok := qr.list[key]
	if !ok {
		return entity.QRSession{}, entity.ErrorQRNotFound
	}

	err := qr.validateQR(val)
	if err != nil {
		_ = qr.delCode(ctx, *val)
		return entity.QRSession{}, err
	}

	return *val, nil
}

func (qr *QR) PollOrConsume(ctx context.Context, deviceCode string) (entity.QRSession, error) {
	qr.mutex.Lock()
	defer qr.mutex.Unlock()
	val, ok := qr.listByDeviceCode[deviceCode]
	if !ok {
		return entity.QRSession{}, entity.ErrorQRNotFound
	}

	err := qr.validateQR(val)
	if err != nil {
		_ = qr.delCode(ctx, *val)

		return entity.QRSession{}, err
	}

	if val.Status == entity.QRStatusApproved || val.Status == entity.QRStatusRejected {
		err = qr.delCode(ctx, *val)
		if err != nil {
			return entity.QRSession{}, err
		}
	}

	return *val, nil
}

func (qr *QR) Approve(ctx context.Context, code int64, userId string) error {
	qr.mutex.Lock()
	defer qr.mutex.Unlock()
	qrCode, ok := qr.list[code]
	if !ok {
		return entity.ErrorQRNotFound
	}

	err := qr.validateQR(qrCode)
	if err != nil {
		_ = qr.delCode(ctx, *qrCode)
		return err
	}

	if qrCode.Status == entity.QRStatusPending {
		qrCode.UserId = userId
		qrCode.Status = entity.QRStatusApproved
	} else {
		return entity.ErrorQRNoApproved
	}

	return nil
}

func (qr *QR) delCode(_ context.Context, val entity.QRSession) error {

	delete(qr.list, val.Code)
	delete(qr.listByDeviceCode, val.DeviceCode)

	return nil
}
