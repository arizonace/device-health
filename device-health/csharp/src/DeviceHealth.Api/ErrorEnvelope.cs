namespace DeviceHealth.Api;

public record ErrorEnvelope
{
  public record Detail
  {
    public string Field {get;}
    public string Message {get;}
    public Detail(string field, string message)
    {
      Field = field;
      Message = message;
    }
  }

  public ErrorCode Code {get;}
  public string Message {get;}  
  public IReadOnlyList<Detail>? Details {get;}

  public ErrorEnvelope (ErrorCode code, string message, IReadOnlyList<Detail>? details)
  {
    Code = code;
    Message = message;
    Details = details;
  }  

  public static ErrorEnvelope Of (ErrorCode code, string message)
  {
    return new ErrorEnvelope(code, message, null);
  }
}
