namespace DeviceHealth.Api;

public enum ErrorCode
{
  ValidationFailed,
  CurrentReadingNotFound,
  ReadingTimestampConflict,
  DatabaseUnavailable,
  ConfigurationUnavailable,
  InternalError
}
