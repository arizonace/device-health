namespace DeviceHealth.Domain.Exceptions;

public class TimestampRangeInvertedException : ArgumentException
{
  public TimestampRangeInvertedException() : base(
    "TimestampRange FromInclusive must not be before ToInclusive",
    "fromInclusive") { }  
}