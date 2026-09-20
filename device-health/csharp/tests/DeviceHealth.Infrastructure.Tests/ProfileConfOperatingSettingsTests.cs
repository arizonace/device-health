using System.Globalization;
using DeviceHealth.Application;
using DeviceHealth.Infrastructure;

namespace DeviceHealth.Infrastructure.Tests;

public class ProfileConfOperatingSettingsTests
{
  private const string DEFAULT_CONF_PATH_TEMPLATE = "~/.config/azonelayer/Practice/DeviceHealth/test.conf"; 
  record LineFormat
  {
    public string Delimiter {get;}
    public string Before {get;}
    public string After {get;}
    public LineFormat(string delimiter, string before, string after)
    {
      Delimiter = delimiter;
      Before = before;
      After = after;
    }
  }
  private static readonly LineFormat cleanLines = new("=", "", "");

  record ConfigItem
  {
    public string Key {get;}
    public string Value {get; set;}
    public ConfigItem(string key, string value)
    {
      Key = key;
      Value = value;
    }

    public string FormatLine(string delimiter = "=", string before = "", string after = "")
    {
      return before + Key + delimiter + Value + after;
    }
    public string FormatLine(LineFormat lineConfig)
    {
      return FormatLine(lineConfig.Delimiter, lineConfig.Before, lineConfig.After);
    }
  }

  interface IConfigFileLine
  {
    string GetLine();
  }

  record NonConfigLine : IConfigFileLine
  {
    public string Line {get;}
    public NonConfigLine(string line) { Line = line; }

    public string GetLine()
    {
      return Line;
    }
  }  

  record FormattedConfigItem : ConfigItem, IConfigFileLine
  {
    public LineFormat Format {get; set;}

    public List<NonConfigLine> CommentsBefore {get;}
    public List<NonConfigLine> CommentsAfter {get;}

    public FormattedConfigItem(string key, string value, LineFormat format) : base(key, value)
    {
      Format = format;
      CommentsBefore = [];
      CommentsAfter = [];
    }

    string FormatLine()
    {
      return FormatLine(Format);
    }

    string IConfigFileLine.GetLine()
    {
      return FormatLine();
    }
  }

  record ConfigSpec : ConfigItem 
  {
    public string GoodValue {get;}

    public ConfigSpec(string key, string goodValue) : base(key, goodValue)
    {
      GoodValue = goodValue;
    }

    public FormattedConfigItem MakeFormattedItem(LineFormat lineFormat)
    {
      return new FormattedConfigItem(Key, Value, lineFormat);
    }

    public FormattedConfigItem MakeFormattedItem(LineFormat lineFormat, string value)
    {
      return new FormattedConfigItem(Key, value, lineFormat);
    }
  }

  private static readonly ConfigSpec MinTempConfig = new ConfigSpec("temperature_minimum", "30");
  private static readonly ConfigSpec MaxTempConfig = new ConfigSpec("temperature_maximum", "50");
  private static readonly ConfigSpec OfflineThresholdConfig = new ConfigSpec("offline_threshold_seconds", "180");
  private static readonly ConfigSpec PostingPeriodConfig = new ConfigSpec("posting_period_seconds", "60");
  private static readonly ConfigSpec StationIdConfig = new ConfigSpec("station_identifier", "test-station");
  private static readonly ConfigSpec LogContentConfig = new ConfigSpec("log_sanitized_content", "true");

  private static readonly double MinTempValue = double.Parse(MinTempConfig.Value, CultureInfo.InvariantCulture);
  private static readonly double MaxTempValue = double.Parse(MaxTempConfig.Value, CultureInfo.InvariantCulture);
  private static readonly int OfflineThresholdValue = int.Parse(OfflineThresholdConfig.Value, CultureInfo.InvariantCulture);
  private static readonly int PostingPeriodValue = int.Parse(PostingPeriodConfig.Value, CultureInfo.InvariantCulture);
  private static readonly string StationIdValue = StationIdConfig.Value;
  private static readonly bool LogContentValue = bool.Parse(LogContentConfig.Value);

  private static readonly OperatingSettingsSnapshot SnapshotValue = new(
    MinTempValue,
    MaxTempValue,
    OfflineThresholdValue,
    PostingPeriodValue,
    StationIdValue,
    LogContentValue);

  class ConfigCollection {
    
  }

  class OperatingConfig
  {
    private readonly ConfigSpec minimumTemperature = MinTempConfig;
    private readonly ConfigSpec maximumTemperature = MaxTempConfig;
    private readonly ConfigSpec offlineThresholdSeconds = OfflineThresholdConfig;
    private readonly ConfigSpec postingPeriodSeconds = PostingPeriodConfig;
    private readonly ConfigSpec stationIdentifier = StationIdConfig;
    private readonly ConfigSpec logSanitizedContent = LogContentConfig;

    public ConfigSpec MyMinimumTemperature => minimumTemperature;
    public ConfigSpec MyMaximumTemperature => maximumTemperature;
    public ConfigSpec MyOfflineThresholdSeconds => OfflineThresholdConfig;
    public ConfigSpec MyPostingPeriodSeconds => postingPeriodSeconds;
    public ConfigSpec MyStationIdentifier => stationIdentifier;
    public ConfigSpec MyLogSanitizedContent => logSanitizedContent;
  }


  private static readonly ConfigSpec[] AllConfig = [
    MinTempConfig, 
    MaxTempConfig, 
    OfflineThresholdConfig, 
    PostingPeriodConfig, 
    StationIdConfig,
    LogContentConfig];

  private static readonly ConfigSpec[] RequiredConfig = [
    MinTempConfig, 
    MaxTempConfig, 
    OfflineThresholdConfig, 
    PostingPeriodConfig, 
    StationIdConfig];

  private static readonly ConfigSpec[] MissingPostingPeriod = [
    MinTempConfig, 
    MaxTempConfig, 
    OfflineThresholdConfig, 
    StationIdConfig,
    LogContentConfig];

  private static readonly ConfigSpec[] ExtraPostingPeriod = [
    MinTempConfig, 
    MaxTempConfig, 
    OfflineThresholdConfig, 
    PostingPeriodConfig, 
    StationIdConfig,
    LogContentConfig,
    PostingPeriodConfig];

  private const string valid_temperature_minimum = "temperature_minimum=30";
  private const string valid_temperature_maximum = "temperature_minimum=30";
  private const string valid_posting_period_seconds = "temperature_minimum=30";
  private const string valid_offline_threshold_seconds= "temperature_minimum=30";
  private const string valid_station_identifier = "temperature_minimum=30";
  private const string valid_log_sanitized_content = "temperature_minimum=30";


  private const string validConfiguration = 
"""
temperature_minimum=30
temperature_maximum=50
posting_period_seconds=60
offline_threshold_seconds=180
station_identifier=test-station
log_sanitized_content=false
""";


  [Fact]
  public void InternalPathConstructor_IsVisibleAndDoesNotThrow()
  {
    new ProfileConfOperatingSettings("NoSuchFile.conf");
  }

  [Theory]
  [InlineData("~/.config")]
  [InlineData("~/config/more/path/file.conf")]
  public void ExpandTilde_ExpandsProfileFolder(string template)
  {
    string expected = TestExpandTilde(template);
    string actual = ProfileConfOperatingSettings.ExpandTilde(template);
    Assert.Equal(expected, actual);
    Assert.NotEqual(expected, template); // verify that something changed.
  }

  [Theory]
  [InlineData("~~/.config")]
  [InlineData("/~/.config")]
  [InlineData("~.config")]
  [InlineData("relative/path/to/somewhere.conf")]
  [InlineData("/absolute/path/to/somewhere.conf")]
  [InlineData("/absolute/path/with/~/to/somewhere.conf")]
  public void ExpandTilde_DoesNotModifyNonMatchingTildes(string template)
  {
    string actual = ProfileConfOperatingSettings.ExpandTilde(template);
    Assert.Equal(template, actual);

    // also verify that the test expander works as well
    Assert.Equal(template, TestExpandTilde(template));
  }


  [Fact]
  public void Constructor_Loads_ValidConfig()
  {
    WriteConfig(GetBaseConfig());
    ProfileConfOperatingSettings testObject = new(DEFAULT_CONF_PATH_TEMPLATE);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
  }


  // === Select the base group of Formatted Config Lines ===
  private static List<FormattedConfigItem> GetBaseConfig(List<ConfigSpec> specs, LineFormat lineFormat)
  {
    return [.. specs.Select((f) => f.MakeFormattedItem(lineFormat))];
  }

  private static List<FormattedConfigItem> GetBaseConfig(HashSet<string> skipKeys, LineFormat lineFormat)
  {
    return GetBaseConfig([.. AllConfig.Where((f) => !skipKeys.Contains(f.Key))], lineFormat);
  }

  private static List<FormattedConfigItem> GetBaseConfig(HashSet<string> skipKeys)
  {
    return GetBaseConfig([.. AllConfig.Where((f) => !skipKeys.Contains(f.Key))], cleanLines);
  }

  private static List<FormattedConfigItem> GetBaseConfig(LineFormat lineFormat)
  {
    return [.. AllConfig.Select((f) => f.MakeFormattedItem(lineFormat))];    
  }

  private static List<FormattedConfigItem> GetBaseConfig()
  {
    return GetBaseConfig(cleanLines);
  }
  
  // === Write the selected formatted lines to disk ===

  private static void WriteConfig(string[] lines)
  {
    File.WriteAllLines(TestExpandTilde(DEFAULT_CONF_PATH_TEMPLATE), lines);
  }

  private static void WriteConfig(List<IConfigFileLine> lines)
  {
    WriteConfig(lines.Select((f) => f.GetLine()).ToArray());    
  }

  private static void WriteConfig(List<FormattedConfigItem> configItems)
  {
    List<IConfigFileLine> lines = [];
    foreach (FormattedConfigItem item in configItems)
    {
      lines.AddRange(item.CommentsBefore);
      lines.Add(item);
      lines.AddRange(item.CommentsAfter);      
    }
    WriteConfig(lines);
  }  

// === Path function ===

  private static string TestExpandTilde(string template)
  {
    if (template.StartsWith("~/")) {
      return Path.Combine(System.Environment.GetFolderPath(Environment.SpecialFolder.UserProfile), template[2..]);
    }
    return template;
  }

}
