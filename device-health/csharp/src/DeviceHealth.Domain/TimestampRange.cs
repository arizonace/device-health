using DeviceHealth.Domain.Exceptions;

namespace DeviceHealth.Domain;

public record TimestampRange
{
  public DateTimeOffset FromInclusive {get;}
  public DateTimeOffset ToInclusive {get;}

  public TimestampRange(DateTimeOffset fromInclusive, DateTimeOffset toInclusive)
  {
    if (fromInclusive > toInclusive) { throw new TimestampRangeInvertedException(); }
    FromInclusive = fromInclusive;
    ToInclusive = toInclusive;
  }
}
