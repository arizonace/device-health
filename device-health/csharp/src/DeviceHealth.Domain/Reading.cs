namespace DeviceHealth.Domain;

public sealed class Reading
{
  public long ReadingId {get;}
  public DeviceName Name {get;}

  public double Temperature {get;}

  public DateTimeOffset Timestamp {get;}

  public Reading(long Id, DeviceName deviceName, double temperature, DateTimeOffset timestamp)
  {    
    if (deviceName == null) { throw new ArgumentNullException(nameof(deviceName)); }
    if (!double.IsFinite(temperature)) { throw new ArgumentException("Temperature must be finite.", nameof(temperature)); }
    if (timestamp == default) { throw new ArgumentException("Timestamp must be set.", nameof(timestamp)); }
    ReadingId = Id;
    Name = deviceName;
    Temperature = temperature;
    Timestamp = timestamp;
  }
}
