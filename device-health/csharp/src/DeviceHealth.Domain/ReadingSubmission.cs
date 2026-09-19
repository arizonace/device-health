namespace DeviceHealth.Domain;

public sealed record class ReadingSubmission
{
  public DeviceName DeviceName { get; }
  public double Temperature { get; }

  public ReadingSubmission(DeviceName deviceName, double temperature)
  {
    ArgumentNullException.ThrowIfNull(deviceName);
    if (!double.IsFinite(temperature))
    {
      throw new ArgumentException("Temperature must be a finite number, not infinity or NaN.", nameof(temperature));
    }
    DeviceName = deviceName;
    Temperature = temperature;
  }
}
