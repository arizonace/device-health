namespace DeviceHealth.Domain;

public record DeviceHealthResult
{
  public DeviceName DeviceName {get;}
  public HealthStatus Status {get;}
  public Reading? LastReadingIfKnown {get;}  

  public DeviceHealthResult(DeviceName deviceName, HealthStatus status, Reading? reading)
  {
    DeviceName = deviceName;
    Status = status;
    LastReadingIfKnown = reading;
  }
}