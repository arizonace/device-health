package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/puddle/v2"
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
	pool   *pgxpool.Pool
	logger ErrorLogger
}

// NewReadingStore creates a ReadingStore.
func NewReadingStore(poolConfig *pgxpool.Config, ctx context.Context, logger ErrorLogger) (*ReadingStore, error) {
	if logger == nil {
		logger = &NullLogger{}
	}
	pool, connErr := pgxpool.NewWithConfig(ctx, poolConfig)
	if connErr != nil {
		return nil, logAndClassifyError(logger, connErr, "connecting to postgres")
	}
	logger.Printf("connected to %s", poolConfig.ConnConfig.Database)
	return &ReadingStore{pool: pool, logger: logger}, nil
}

// Close closes the pool held by the ReadingStore.
func (r *ReadingStore) Close() {
	if r.pool != nil {
		r.pool.Close()
	}
}

func logAndClassifyError(logger ErrorLogger, err error, when string) error {
	if errors.Is(err, app.ErrUnclassifiedDatabaseError) {
		return err // the error is already classified at the app layer
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrReadingNotFound
	}

	if errors.Is(err, puddle.ErrClosedPool) {
		return app.ErrDatabaseUnavailable
	}

	if errors.Is(err, puddle.ErrNotAvailable) {
		return app.ErrDatabaseUnavailable
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "uq_go_readings_device_name_timestamp" {
			return app.ErrReadingTimestampConflict
		}
	}

	var pgConnErr *pgconn.ConnectError
	if errors.As(err, &pgConnErr) {
		return app.ErrDatabaseUnavailable
	}

	logger.Printf("Error [%v] when %s.", err, when)
	return app.ErrUnclassifiedDatabaseError
}

func (r *ReadingStore) logAndClassifyError(err error, when string) error {
	return logAndClassifyError(r.logger, err, when)
}

func (r *ReadingStore) invalidReadingData(err error, id int64, deviceName string, temperature float64, timestamp time.Time, when string) error {
	r.logger.Printf("Invalid reading data id: %d, deviceName: '%s', temperature: %v, timestamp: %v, when %s, err: [%v]", id, deviceName, temperature, timestamp, when, err)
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
		return domain.Reading{}, r.invalidReadingData(err, rowReadingId, submission.Device().String(), submission.Temperature().Value(), readingTimestamp.UTC(), "inserting reading")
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
		return nil, r.logAndClassifyError(err, "finding reading")
	}
	reading, err := domain.NewReadingFromData(rowReadingId, readingName, readingValue, readingTimestamp.UTC())
	if err != nil {
		return nil, r.invalidReadingData(err, rowReadingId, readingName, readingValue, readingTimestamp.UTC(), "finding reading")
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
		return nil, r.logAndClassifyError(err, "querying for reading range")
	}

	readings := make([]domain.Reading, 0)
	var id int64
	var name string
	var value float64
	var timestamp time.Time
	_, err = pgx.ForEachRow(rows, []any{&id, &name, &value, &timestamp}, func() error {
		reading, err := domain.NewReadingFromData(id, name, value, timestamp.UTC())
		if err != nil {
			return r.invalidReadingData(err, id, name, value, timestamp.UTC(), "creating reading object")
		} else {
			readings = append(readings, reading)
		}
		return nil
	})
	if err != nil {
		return nil, r.logAndClassifyError(err, "getting reading range")
	}

	return readings, nil
}

// Ping issues a ping command against the database to verify a connection.
func (r *ReadingStore) Ping(ctx context.Context) error {
	err := r.pool.Ping(ctx)
	if err != nil {
		return r.logAndClassifyError(err, "pinging database")
	}
	return nil
}
