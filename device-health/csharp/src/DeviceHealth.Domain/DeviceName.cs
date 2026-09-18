using System.Text.RegularExpressions;

namespace DeviceHealth.Domain;

public sealed class DeviceName
{
  private static readonly Regex NamePattern = new Regex(@"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$");

  public string Name {get; }

  public DeviceName(string name)
  {
    ValidateName(name);
    Name = name;
  }

  public static bool IsValidName(string name)
  {
    if (name == null) { throw new ArgumentNullException(nameof(name));}
    return NamePattern.IsMatch(name);
  }

  private static void ValidateName(string name)
  {
    if (!IsValidName(name))
    {
      throw new ArgumentException( "Invalid DeviceName name", nameof(name));
    }
  }
}
