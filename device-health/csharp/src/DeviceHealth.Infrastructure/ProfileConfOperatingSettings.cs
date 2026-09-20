namespace DeviceHealth.Infrastructure;

using System.Globalization;
using DeviceHealth.Application;

public class ProfileConfOperatingSettings : ILiveSettingsProvider
{
  private const string DEFAULT_CONF_PATH_TEMPLATE = "~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf";  
  private string confPath;
  private FileInfo? confFileInfo = null;
  private DateTimeOffset confFileModifyTimeUtc = default;
  private OperatingSettingsSnapshot? lastGoodSettings = null;

  private Mutex settingsMutex;

  public ProfileConfOperatingSettings() : this(DEFAULT_CONF_PATH_TEMPLATE)
  {
  }

  internal ProfileConfOperatingSettings(string confPathOverride)
  {
    settingsMutex = new Mutex();
    confPath = ExpandTilde(confPathOverride);
    initConfFile();
  }

  private void initConfFile()
  {
    try
    {
      confFileInfo = new FileInfo(confPath);      
      readConfFile(confFileInfo);
    }
    catch (Exception ex)
    {
      Console.WriteLine("===DIAG=== Exception Initializing OperatingSettings: " + ex.Message);
    }     
  }
  

  public OperatingSettingsSnapshot GetCurrent()
  {
    lock(settingsMutex) 
    {
      checkRefresh();
      if (lastGoodSettings != null)
      {
        return lastGoodSettings;
      }
      else
      {
        throw new InvalidDataException("No configuration file was loaded.");
      }
    }
  }

  private void checkRefresh()
  {
    try {
      // In case the file has only recently been put in place
      if (confFileInfo == null) { confFileInfo = new FileInfo(confPath); }

      if (confFileInfo != null)
      {
        confFileInfo.Refresh(); // The last write time is not updated unless we refresh
        // look for any change in the write time. It may be copied from a backup.
        if (confFileModifyTimeUtc == default || confFileModifyTimeUtc != confFileInfo.LastWriteTimeUtc) {
          readConfFile(confFileInfo);
        }
      }
    }
    catch (Exception ex)
    {
      Console.WriteLine("===DIAG=== Exception Checking Conf File Update: " + ex.Message);
    }
  }

  private bool ignoreConfLine(string line)
  {
    if (string.IsNullOrWhiteSpace(line)) { return true; }
    if (line[0] == '#' || line[0] == ';') { return true; }
    return false;
  }

  private void readConfFile(FileInfo fileInfo)
  {
    OperatingSettingsData confData = new OperatingSettingsData();
    string parsing = "";
    int lineNumber = 0;
    try
    {
      // Any errors in the file result in aborting the whole read.
      // Set the last write time now so if we fail reading the file, we won't try again until the file has changed.
      confFileModifyTimeUtc = fileInfo.LastWriteTimeUtc; 

      foreach (string untrimmed in File.ReadLines(fileInfo.FullName))
      {  
        ++lineNumber;
        string line = untrimmed.Trim();
        if (ignoreConfLine(line)) { continue; }
        string[] parts = line.Split('=', 2, StringSplitOptions.TrimEntries);
        if (parts.Length == 2)
        {
          parsing = parts[0];
          switch (parsing)
          {
            case "temperature_minimum":
              if (confData.MinimumTemperature != null) { throw new InvalidDataException("temperature_minimum repeated"); }
              confData.MinimumTemperature = double.Parse(parts[1], CultureInfo.InvariantCulture);
            break;
            case "temperature_maximum":
              if (confData.MaximumTemperature != null) { throw new InvalidDataException("temperature_maximum repeated"); }
              confData.MaximumTemperature = double.Parse(parts[1], CultureInfo.InvariantCulture);
            break;
            case "offline_threshold_seconds":
              if (confData.OfflineThresholdSeconds != null) { throw new InvalidDataException("offline_threshold_seconds repeated"); }
              confData.OfflineThresholdSeconds = int.Parse(parts[1], CultureInfo.InvariantCulture);
            break;
            case "posting_period_seconds":
              if (confData.PostingPeriodSeconds != null) { throw new InvalidDataException("posting_period_seconds repeated"); }
              confData.PostingPeriodSeconds = int.Parse(parts[1], CultureInfo.InvariantCulture);
            break;
            case "station_identifier":
              if (confData.StationIdentifier != null) { throw new InvalidDataException("station_identifier repeated"); }
              if (string.IsNullOrWhiteSpace(parts[1])) { throw new InvalidDataException("station_identifier is empty");}
              confData.StationIdentifier = parts[1];
            break;
            case "log_sanitized_content":
              if (confData.LogSanitizedContent != null) { throw new InvalidDataException("log_sanitized_content repeated"); }
              confData.LogSanitizedContent = bool.Parse(parts[1]);
            break;
            default:
              throw new InvalidDataException("Unrecognized configuration key: " + parsing);
          }
          parsing = "";
        }
      }

      if (confData.HasAllRequiredFields())
      {
        OperatingSettingsSnapshot newSettings = new OperatingSettingsSnapshot(
          confData.MinimumTemperature.GetValueOrDefault(),
          confData.MaximumTemperature.GetValueOrDefault(),
          confData.OfflineThresholdSeconds.GetValueOrDefault(),
          confData.PostingPeriodSeconds.GetValueOrDefault(),
          confData.StationIdentifier!,
          confData.LogSanitizedContent.GetValueOrDefault(false));

        if (lastGoodSettings == null || lastGoodSettings != newSettings)
        {          
          lastGoodSettings = newSettings;          
          Console.WriteLine("===DIAG=== Updated Settings.");
        }
      }
      else
      {
        throw new InvalidDataException("Missing Required Fields: " + confData.GetMissingRequiredFields());
      }
    }
    catch (Exception ex)
    {
      Console.WriteLine("===DIAG=== Exception Reading Conf File: " + ex.Message);
    } 
    finally
    {
      string message = "===DIAG=== On line number: " + lineNumber.ToString();
      if (parsing.Length > 0)
      {
        message += ", while parsing: " + parsing;
      }
      Console.WriteLine(message);
    }
  }

  internal static string ExpandTilde(string path)
  {
      if (path.StartsWith("~/") || path == "~")
      {
          string home = Environment.GetFolderPath(Environment.SpecialFolder.UserProfile);
          path = path == "~" ? home : Path.Combine(home, path[2..]);
      }
      Console.WriteLine("===DIAG=== Expanded Conf Path Is: " + path);
      return path;
  }  
}
