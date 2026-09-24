using DeviceHealth.Application.Exceptions;
using DeviceHealth.Domain;

namespace DeviceHealth.Application;

public class DeviceHealthService : DeviceHealthServiceInfrastructure, IDeviceHealthService
{
  private HealthEvaluator healthEvaluator;

  public DeviceHealthService(
      ILiveSettingsProvider settingsProvider, 
      IReadingRepository repository,
      HealthEvaluator healthEvaluator,
      TimeProvider timeProvider)  : 
    base (settingsProvider, repository, timeProvider)
  {
    this.healthEvaluator = healthEvaluator;
  }

  public async Task<ServiceHealth> GetServiceHealth()
  {
    ServiceSnapshot service = StartResponse();
    int responseCount = service.ResponseIndex;
    bool databaseAvailable = service.Repository.IsAvailable();
    ServiceHealth.ServiceStatus serviceStatus = databaseAvailable ?  
      ServiceHealth.ServiceStatus.Healthy : 
      ServiceHealth.ServiceStatus.Degraded;
    DateTimeOffset now = DateTimeOffset.UtcNow;
    return new ServiceHealth(
      serviceStatus,
      service.Settings.StationIdentifier,
      service.ResponseStarted,
      (int)(service.ResponseStarted - ServiceStarted).TotalSeconds,
      databaseAvailable,
      responseCount); 
  }

  public async Task<Reading> GetCurrentReading(DeviceName deviceName)
  {
    ServiceSnapshot service = StartResponse();
    Reading? reading = await service.Repository.GetCurrentAsync(deviceName) ?? throw new ReadingNotFoundException(deviceName.Value);
    return reading;
  }

  public async Task<DeviceHealthResult> GetDeviceHealth(DeviceName deviceName)
  {
    ServiceSnapshot service = StartResponse();
    Reading? reading = await service.Repository.GetCurrentAsync(deviceName);
    return new DeviceHealthResult(deviceName, healthEvaluator.EvaluateHealthStatus(reading, service.Settings, Now()), reading);
  }


  public async Task<IReadOnlyList<Reading>> GetReadingsRange(DeviceName deviceName, TimestampRange timestampRange)
  {
    ServiceSnapshot service = StartResponse();
    return await service.Repository.GetRangeAsync(deviceName, timestampRange.FromInclusive, timestampRange.ToInclusive);
  }

  public async Task<Reading> RecordDeviceReading(ReadingSubmission submission)
  {
    ServiceSnapshot service = StartResponse();
    return await service.Repository.RecordAsync(submission);
  }
}