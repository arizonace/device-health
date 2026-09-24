namespace DeviceHealth.Application.Exceptions;

// Client facing exception with API safe message
public class ReadingNotFoundException : Exception
{
  public ReadingNotFoundException(string deviceName) : base ($"No reading found for device '{deviceName}'.")
  {    
  }  
}
