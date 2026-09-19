namespace DeviceHealth.Domain;

public interface IHealthThresholds
{
  double MinimumTemperature {get;}
  double MaximumTemperature {get;}
  int OfflineThresholdSeconds {get;}
  TimeSpan OfflineThreshold {get;}  

  bool IsHealthyTemperature(double temperature)
  {
    return temperature >= MinimumTemperature && temperature <= MaximumTemperature;
  }  
}