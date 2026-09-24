namespace DeviceHealth.Application;

public class DeviceHealthServiceInfrastructure
{
  private readonly ILiveSettingsProvider settingsProvider;
  private readonly IReadingRepository repository;

  protected readonly TimeProvider timeProvider;
  public DateTimeOffset ServiceStarted {get;}
  public int ResponseCount  {get; private set;}

  protected DeviceHealthServiceInfrastructure(ILiveSettingsProvider settingsProvider, IReadingRepository repository, TimeProvider timeProvider)
  {
    ServiceStarted = DateTimeOffset.UtcNow;
    this.settingsProvider = settingsProvider;
    this.repository = repository;
    this.timeProvider = timeProvider;
    ResponseCount = 0;   
  }

  protected record ServiceSnapshot
  {
    public OperatingSettingsSnapshot Settings {get;}
    public IReadingRepository Repository {get;}
    public DateTimeOffset ResponseStarted {get;}
    public int ResponseIndex {get;}

    public ServiceSnapshot(OperatingSettingsSnapshot settings, IReadingRepository repository, int responseIndex, DateTimeOffset responseStarted)
    {
      Settings = settings;
      Repository = repository;
      ResponseIndex = responseIndex;
      ResponseStarted =  responseStarted;
    }
  }

  protected DateTimeOffset Now()
  {
    return timeProvider.GetUtcNow();
  }

  protected ServiceSnapshot StartResponse()
  {
    int responseIndex = ResponseCount++; // Always increment, even for failed responses.
    return new ServiceSnapshot(settingsProvider.GetCurrent(), repository, responseIndex, Now());
  }  
}