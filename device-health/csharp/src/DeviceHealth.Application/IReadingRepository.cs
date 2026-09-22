using DeviceHealth.Domain;

namespace DeviceHealth.Application;

public interface IReadingRepository
{
    Task<Reading> RecordAsync(ReadingSubmission reading, CancellationToken cancellationToken = default);
    Task<Reading> RecordAsync(TimedReadingSubmission reading, CancellationToken cancellationToken = default);
    Task<Reading?> GetCurrentAsync(DeviceName deviceName, CancellationToken cancellationToken = default);
    Task<IReadOnlyList<Reading>> GetRangeAsync(
        DeviceName deviceName,
        DateTimeOffset fromInclusive,
        DateTimeOffset toInclusive,
        CancellationToken cancellationToken = default);
}