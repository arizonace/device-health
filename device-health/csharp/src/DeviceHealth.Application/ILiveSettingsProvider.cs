namespace DeviceHealth.Application;

public interface ILiveSettingsProvider
{
  OperatingSettingsSnapshot GetCurrent();
}
