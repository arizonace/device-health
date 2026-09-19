namespace DeviceHealth.Application;

interface ILiveSettingsProvider
{
  OperatingSettingsSnapshot GetCurrent();
}

