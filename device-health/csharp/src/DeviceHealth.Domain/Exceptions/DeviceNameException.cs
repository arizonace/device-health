namespace DeviceHealth.Domain.Exceptions;

public class DeviceNameException : ArgumentException
{
  public DeviceNameException () : base (
    "Device name must contain 1–64 ASCII letters, digits, hyphens, or underscores and begin with a letter or digit.",
    "deviceName"
  ) { }  
}