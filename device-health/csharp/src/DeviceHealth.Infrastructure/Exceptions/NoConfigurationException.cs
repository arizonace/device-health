namespace DeviceHealth.Infrastructure.Exceptions;

public class NoConfigurationException : Exception
{
  public NoConfigurationException() : base ("No configuration was loaded") {}
}