using System.Globalization;
using System.Reflection;
using DeviceHealth.Application;
using DeviceHealth.Infrastructure;

namespace DeviceHealth.Infrastructure.Tests;

public class ProfileConfOperatingSettingsTests
{
  const int WRITE_CONFIG_DELAY_MILLIS = 100;
  private static volatile int fileNumber = 1000;
  private static int NextNumber()
  {
    int nextNumber = fileNumber++;
    return nextNumber;
  }  
  private const string DEFAULT_CONF_PATH_TEMPLATE_BASE = "~/.config/azonelayer/Practice/DeviceHealth"; 
  private static string GetNextConfFilePath()
  {
    return Path.Combine(DEFAULT_CONF_PATH_TEMPLATE_BASE, "test" + NextNumber().ToString() + ".conf");
  }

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

    public string FormatLine(string delimiter, string before, string after)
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


  private static readonly ConfigSpec[] AllConfig = [
    MinTempConfig, 
    MaxTempConfig, 
    OfflineThresholdConfig, 
    PostingPeriodConfig, 
    StationIdConfig,
    LogContentConfig];

  [Fact]
  public void InternalPathConstructor_DoesNotThrowForMissingFile()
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
    string path = WriteConfig(GetBaseConfig());
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
  }

  [Fact]
  public void Constructor_Loads_SpacesAroundEqualsAndLeadingAndTrailingSpaces()
  {
    string path = WriteConfig(GetBaseConfig(new LineFormat(" = ", " ", " ")));
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
  }

[Fact]
  public void MissingLogSanitizedContent_DefaultsToFalse()
  {
    HashSet<string> skipKeys = ["log_sanitized_content"];
    string path = WriteConfig(GetBaseConfig(skipKeys));
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.False(actual.LogSanitizedContent);
  }

  [Fact]
  public void MissingPostingPeriod_DoesNotLoad()
  {
    HashSet<string> skipKeys = ["posting_period_seconds"];
    string path = WriteConfig(GetBaseConfig(skipKeys));
    ProfileConfOperatingSettings testObject = new(path);
    InvalidDataException ex = Assert.Throws<InvalidDataException>(() => testObject.GetCurrent());
    Assert.Contains("No configuration file was loaded.", ex.Message);
  }

  [Fact]
  public void ExtraPostingPeriod_DoesNotLoad()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    config.Add(new FormattedConfigItem(PostingPeriodConfig.Key, PostingPeriodConfig.Value, cleanLines));
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    InvalidDataException ex = Assert.Throws<InvalidDataException>(() => testObject.GetCurrent());
    Assert.Contains("No configuration file was loaded.", ex.Message);
  }

  [Fact]
  public void UnrecognizedKey_DoesNotLoad()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    config.Add(new FormattedConfigItem("alarm_temperature", "1000.0", cleanLines));
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    InvalidDataException ex = Assert.Throws<InvalidDataException>(() => testObject.GetCurrent());
    Assert.Contains("No configuration file was loaded.", ex.Message);
  }

  [Fact]
  public void DecimalInt_DoesNotLoad()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    config.Where((f) => f.Key == OfflineThresholdConfig.Key).First().Value = OfflineThresholdConfig.Value + ".0";
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    InvalidDataException ex = Assert.Throws<InvalidDataException>(() => testObject.GetCurrent());
    Assert.Contains("No configuration file was loaded.", ex.Message);
  }

  [Fact]
  public void DecimalDecimal_DoesLoad()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    config.Where((f) => f.Key == MinTempConfig.Key).First().Value = MinTempConfig.Value + ".0";
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
  }

  [Fact]
  public void ModifiedFile_Reloads()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);

    // Change the max and min temperature
    double newMinTemp = SnapshotValue.MinimumTemperature - 1.0;
    double newMaxTemp = SnapshotValue.MaximumTemperature + 1.0;
    config.Where((f) => f.Key == MinTempConfig.Key).First().Value = newMinTemp.ToString();
    config.Where((f) => f.Key == MaxTempConfig.Key).First().Value = newMaxTemp.ToString();
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    WriteConfig(config, path);
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    actual = testObject.GetCurrent();
    Assert.Equal(newMinTemp, actual.MinimumTemperature);
    Assert.Equal(newMaxTemp, actual.MaximumTemperature);
  }

[Fact]
  public void InvalidFile_DoesNotReload()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    string path = WriteConfig(config);
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);

    // Swap the max and min temperature
    config.Where((f) => f.Key == MinTempConfig.Key).First().Value = MaxTempConfig.Value;
    config.Where((f) => f.Key == MaxTempConfig.Key).First().Value = MinTempConfig.Value;
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    WriteConfig(config, path);
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
  }

[Fact]
  public void ReloadedFileWithoutLog_UpdatesToFalse()
  {
    string path = WriteConfig(GetBaseConfig());
    ProfileConfOperatingSettings testObject = new(path);
    OperatingSettingsSnapshot actual = testObject.GetCurrent();
    Assert.Equal(SnapshotValue, actual);
    Assert.True(actual.LogSanitizedContent);

    // Remove log_sanitized_content and write the file again.
    HashSet<string> skipKeys = ["log_sanitized_content"];
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    WriteConfig(GetBaseConfig(skipKeys), path);
    Thread.Sleep(WRITE_CONFIG_DELAY_MILLIS);
    actual = testObject.GetCurrent();
    Assert.False(actual.LogSanitizedContent);
  }

  [Fact]
  public void Constructor_Loads_Comments()
  {
    List<FormattedConfigItem> config = GetBaseConfig();
    config.First().CommentsBefore.Add(new NonConfigLine("# DeviceHealth configuration file"));
    config.Find((f) => f.Key == MinTempConfig.Key)!.CommentsBefore.Add(new NonConfigLine(" ; This must not be more than the maximum"));
    config.Find((f) => f.Key == MaxTempConfig.Key)!.CommentsAfter.Add(new NonConfigLine(" ")); // Whitespace only line
    config.Find((f) => f.Key == StationIdConfig.Key)!.CommentsBefore.Add(new NonConfigLine("")); // Blank line
    config.Find((f) => f.Key == StationIdConfig.Key)!.CommentsAfter.Add(new NonConfigLine("#station_identifier=other-station")); // Alternate line
    config.Last().CommentsAfter.Add(new NonConfigLine(" ")); // Whitespace at end
    string path = WriteConfig(config);

    ProfileConfOperatingSettings testObject = new(path);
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

  private static string WriteConfig(string[] lines, string path)
  {
    File.WriteAllLines(TestExpandTilde(path), lines);
    return path;
  }

  private static string WriteConfig(string[] lines)
  {
    string path = TestExpandTilde(GetNextConfFilePath());
    return WriteConfig(lines, path);
  }

  private static string WriteConfig(List<IConfigFileLine> lines, string path)
  {
    return WriteConfig(lines.Select((f) => f.GetLine()).ToArray(), path);
  }

  private static string WriteConfig(List<IConfigFileLine> lines)
  {
    return WriteConfig(lines.Select((f) => f.GetLine()).ToArray());    
  }

  private static List<IConfigFileLine> GetLines(List<FormattedConfigItem> configItems)
  {
    List<IConfigFileLine> lines = [];
    foreach (FormattedConfigItem item in configItems)
    {
      lines.AddRange(item.CommentsBefore);
      lines.Add(item);
      lines.AddRange(item.CommentsAfter);      
    }
    return lines;    
  }

  private static string WriteConfig(List<FormattedConfigItem> configItems)
  {
    return WriteConfig(GetLines(configItems));
  }

  private static string WriteConfig(List<FormattedConfigItem> configItems, string path)
  {
    return WriteConfig(GetLines(configItems), path);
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
