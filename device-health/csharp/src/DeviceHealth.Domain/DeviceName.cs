using System.Text.RegularExpressions;
using DeviceHealth.Domain.Exceptions;

namespace DeviceHealth.Domain;

public sealed record DeviceName
{
    private static readonly Regex NamePattern =
        new(@"\A[A-Za-z0-9][A-Za-z0-9_-]{0,63}\z",
            RegexOptions.CultureInvariant);

    public string Value { get; }

    public DeviceName(string value)
    {
        ArgumentNullException.ThrowIfNull(value);

        if (!NamePattern.IsMatch(value))
        {
            throw new DeviceNameException();
        }

        Value = value;
    }

    public static bool IsValid(string? value) =>
        value is not null && NamePattern.IsMatch(value);
}