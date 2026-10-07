package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrorLogger is an injectable narrow interface used for logging
type ErrorLogger interface {
	Printf(format string, args ...any)
}

// NullLogger implements ErrorLogger by ignoring log requests.
type NullLogger struct {
}

func (n *NullLogger) Printf(format string, args ...any) {}

// ReadingStore communicates with the PostgreSQL database.
type ReadingStore struct {
	poolConfig *pgxpool.Config
	pool       *pgxpool.Pool
	logger     ErrorLogger
}

// NewReadingStore creates a ReadingStore.
func NewReadingStore(poolConfig *pgxpool.Config, ctx context.Context, logger ErrorLogger) (*ReadingStore, error) {
	if logger == nil {
		logger = &NullLogger{}
	}
	pool, connErr := pgxpool.NewWithConfig(ctx, poolConfig)
	if connErr != nil {
		logger.Printf("Failed to connect to database: %v", connErr)
		return nil, ErrFailedConnect
	}
	return &ReadingStore{pool: pool, poolConfig: poolConfig, logger: logger}, nil
}

// Close closes the pool held by the ReadingStore.
func (r *ReadingStore) Close() {
	if r.pool != nil {
		r.pool.Close()
		r.pool = nil
	}
	if r.poolConfig != nil {
		r.poolConfig = nil
	}
}

func (r *ReadingStore) logAndClassifyError(err error, when string) error {
	r.logger.Printf("Error [%v] when %s.", err, when)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrReadingNotFound
	}

	var pgconnErr *pgconn.PgError = nil
	if errors.As(err, &pgconnErr) {
		if pgconnErr.Code == "23505" && pgconnErr.ConstraintName == "uq_go_readings_device_name_timestamp" {
			return app.ErrReadingTimestampConflict
		}
	}

	if strings.Contains(err.Error(), "closed pool") {
		r.logger.Printf("Error [%v] when %s.", err, when)
		return app.ErrDatabaseUnavailable
	}

	return app.ErrUnclassifiedDatabaseError
}

// InsertReading takes a ReadingSubmission and inserts it into the table as a reading row and returns the Reading.
func (r *ReadingStore) InsertReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	sql := "INSERT INTO go_readings (device_name, value) VALUES ($1, $2) RETURNING reading_id, timestamp;"
	result := r.pool.QueryRow(ctx, sql, submission.Device().String(), submission.Temperature().Value())

	var rowReadingId int64
	var readingTimestamp time.Time
	err := result.Scan(&rowReadingId, &readingTimestamp)
	if err != nil {
		return domain.Reading{}, r.logAndClassifyError(err, "inserting reading")
	}
	reading, err := domain.NewReadingFromData(rowReadingId, submission.Device().String(), submission.Temperature().Value(), readingTimestamp.UTC())
	if err != nil {
		r.logger.Printf("Error [%v] creating reading object with %v,%v,%v,%v", err, rowReadingId, submission.Device().String(), submission.Temperature().Value(), readingTimestamp.UTC())
		return domain.Reading{}, ErrDataShape
	}
	return reading, nil
}

// FindCurrentReading finds the last inserted Reading (by reading_id) for a device.
func (r *ReadingStore) FindCurrentReading(ctx context.Context, deviceName domain.DeviceName) (*domain.Reading, error) {
	sql := "SELECT reading_id, device_name, value, timestamp FROM go_readings WHERE device_name = $1 ORDER BY reading_id DESC LIMIT 1;"
	query := r.pool.QueryRow(ctx, sql, deviceName.String())

	var rowReadingId int64
	var readingName string
	var readingValue float64
	var readingTimestamp time.Time
	err := query.Scan(&rowReadingId, &readingName, &readingValue, &readingTimestamp)
	if err != nil {
		return nil, r.logAndClassifyError(err, "querying for reading")
	}
	reading, err := domain.NewReadingFromData(rowReadingId, readingName, readingValue, readingTimestamp.UTC())
	if err != nil {
		r.logger.Printf("Error [%v] creating reading object with %v,%v,%v,%v", err, rowReadingId, readingName, readingValue, readingTimestamp.UTC())
		return nil, ErrDataShape
	}
	return &reading, nil
}

// GetReadingRange gets all readings for a device within an inclusive time range.
func (r *ReadingStore) GetReadingRange(ctx context.Context, deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	sql := "SELECT reading_id, device_name, value, timestamp FROM go_readings WHERE device_name = $1 AND timestamp >= $2 AND timestamp <= $3 ORDER BY timestamp;"
	rows, err := r.pool.Query(ctx, sql, deviceName.String(), timeRange.FromInclusive().Value(), timeRange.ToInclusive().Value())
	if errors.Is(err, pgx.ErrNoRows) {
		return []domain.Reading{}, nil
	} else if err != nil {
		return nil, r.logAndClassifyError(err, "querying for readings")
	}

	readings := make([]domain.Reading, 0)
	var id int64
	var name string
	var value float64
	var timestamp time.Time
	_, err = pgx.ForEachRow(rows, []any{&id, &name, &value, &timestamp}, func() error {
		reading, err := domain.NewReadingFromData(id, name, value, timestamp.UTC())
		if err != nil {
			r.logger.Printf("Error [%v] creating reading object with %v,%v,%v,%v.", err, id, name, value, timestamp.UTC())
			return ErrDataShape
		} else {
			readings = append(readings, reading)
		}
		return nil
	})
	if err != nil {
		return nil, r.logAndClassifyError(err, "getting readings")
	}

	return readings, nil
}

// Ping issues a ping command against the database to verify a connection.
func (r *ReadingStore) Ping(ctx context.Context) error {
	err := r.pool.Ping(ctx)
	if err != nil {
		r.logger.Printf("Error pinging database: %v", err)
		return app.ErrDatabaseUnavailable
	}
	return nil
}
