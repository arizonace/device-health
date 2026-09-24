using DeviceHealth.Domain;

namespace DeviceHealth.Application;

public interface IDeviceHealthService
{
  Task<ServiceHealth> GetServiceHealth();
  Task<DeviceHealthResult> GetDeviceHealth(DeviceName deviceName);
  Task<Reading> RecordDeviceReading(ReadingSubmission submission);
  Task<Reading> GetCurrentReading(DeviceName deviceName);
  Task<IReadOnlyList<Reading>> GetReadingsRange(DeviceName deviceName, TimestampRange timestampRange);
}