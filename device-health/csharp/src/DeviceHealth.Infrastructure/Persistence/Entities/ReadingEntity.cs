namespace DeviceHealth.Infrastructure.Persistence.Entities;

public class ReadingEntity
{
    public long ReadingId { get; set; }
    public string DeviceName { get; set; } = null!;
    public DateTimeOffset Timestamp { get; set; }
    public double Value { get; set; }
}
