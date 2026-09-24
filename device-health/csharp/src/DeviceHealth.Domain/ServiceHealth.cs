namespace DeviceHealth.Domain;

public record ServiceHealth
{
  public enum ServiceStatus
  {
    Healthy,
    Degraded
  }

  public ServiceStatus Status {get;}
  public string StationIdentifier {get;}
  public DateTimeOffset CurrentTime {get;}
  public int UptimeSeconds {get;}
  public bool DatabaseAvailable {get;}
  public int ResponseCount {get;}

  public ServiceHealth(
    ServiceStatus status, string stationIdentifier, DateTimeOffset currentTime, int uptimeSeconds, bool databaseAvailable, int responseCount)
  {
    this.Status = status;
    StationIdentifier = stationIdentifier;
    CurrentTime = currentTime;
    UptimeSeconds = uptimeSeconds;
    DatabaseAvailable = databaseAvailable;
    ResponseCount = responseCount;
  } 
}
