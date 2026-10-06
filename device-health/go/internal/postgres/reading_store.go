package postgres

import (
	"context"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReadingStore struct {
	poolConfig     *pgxpool.Config
	pool           *pgxpool.Pool
	internalErrors []error
}

func NewReadingStore(poolConfig *pgxpool.Config, ctx context.Context) (*ReadingStore, error) {
	internalErrors := make([]error, 0)
	var err error = nil
	pool, connErr := pgxpool.NewWithConfig(ctx, poolConfig)
	if connErr != nil {
		internalErrors = append(internalErrors, connErr)
		err = ErrFailedConnect
	}
	return &ReadingStore{pool: pool, poolConfig: poolConfig, internalErrors: internalErrors}, err
}

func (r *ReadingStore) Close() {
	if r.pool != nil {
		r.pool.Close()
		r.pool = nil
	}
	if r.poolConfig != nil {
		r.poolConfig = nil
	}
}

func (r *ReadingStore) Ready() bool {
	return r.pool != nil
}

func (r *ReadingStore) InsertReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	if !r.Ready() {
		return domain.Reading{}, ErrNotConnected
	}
	sql := "INSERT INTO go_readings (device_name, value) VALUES ($1, $2);"
	result, err := r.pool.Exec(ctx, sql, submission.Device().String(), submission.Temperature().Value())
	if err != nil {
		r.internalErrors = append(r.internalErrors, err)
		return domain.Reading{}, ErrDbExec
	}
	if !result.Insert() {
		return domain.Reading{}, ErrDbOperation
	}

	sql = "SELECT reading_id, device_name, value, timestamp FROM go_readings WHERE device_name = $1 ORDER BY reading_id DESC LIMIT 1;"
	query := r.pool.QueryRow(ctx, sql, submission.Device().String())

	var rowReadingId int64
	var readingName string
	var readingValue float64
	var readingTimestamp time.Time
	err = query.Scan(&rowReadingId, &readingName, &readingValue, &readingTimestamp)
	if err != nil {
		r.internalErrors = append(r.internalErrors, err)
		return domain.Reading{}, ErrDbQuery
	}
	reading, err := domain.NewReadingFromData(rowReadingId, readingName, readingValue, readingTimestamp.UTC())
	if err != nil {
		r.internalErrors = append(r.internalErrors, err)
		return domain.Reading{}, ErrDataShape
	}
	return reading, nil
}

func (r *ReadingStore) FindCurrentReading(ctx context.Context, deviceName domain.DeviceName) (*domain.Reading, error) {
	//TODO implement me
	panic("implement me")
}

func (r *ReadingStore) GetReadingRange(ctx context.Context, deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	//TODO implement me
	panic("implement me")
}

func (r *ReadingStore) Ping(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
