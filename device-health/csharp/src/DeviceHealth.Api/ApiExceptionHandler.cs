using DeviceHealth.Application.Exceptions;
using DeviceHealth.Domain.Exceptions;
using DeviceHealth.Infrastructure.Exceptions;
using Microsoft.AspNetCore.Diagnostics;
using Microsoft.EntityFrameworkCore;
using Npgsql;

namespace DeviceHealth.Api;

public class ApiExceptionHandler : IExceptionHandler
{

  private readonly ILogger<ApiExceptionHandler> logger;

   public ApiExceptionHandler(ILogger<ApiExceptionHandler> logger)
  {
        this.logger = logger;
  }

  public async ValueTask<bool> TryHandleAsync(HttpContext httpContext, Exception exception, CancellationToken cancellationToken)
  {
    var (statusCode, envelope) = exception switch
    {
      DeviceNameException ex => (
        StatusCodes.Status400BadRequest, 
        ErrorEnvelope.Of(ErrorCode.ValidationFailed, ex.Message)),  // ex.Message is safe

      TimestampRangeInvertedException ex => (
        StatusCodes.Status400BadRequest, 
        ErrorEnvelope.Of(ErrorCode.ValidationFailed, ex.Message)),  // ex.Message is safe

      ReadingNotFoundException ex => (
        StatusCodes.Status404NotFound, 
        ErrorEnvelope.Of(ErrorCode.CurrentReadingNotFound, ex.Message)), // ex.Message is safe

      NoConfigurationException ex => (
        StatusCodes.Status503ServiceUnavailable,
        ErrorEnvelope.Of(ErrorCode.ConfigurationUnavailable, ex.Message)), // ex.Message is safe
      
      DbUpdateException ex when IsUniqueViolation(ex) => (
        StatusCodes.Status409Conflict,
        ErrorEnvelope.Of(ErrorCode.ReadingTimestampConflict, "A reading already exists for this device and timestamp.")),

      NpgsqlException => (StatusCodes.Status503ServiceUnavailable,
          ErrorEnvelope.Of(ErrorCode.DatabaseUnavailable, "The database is currently unavailable.")),

      _ => (StatusCodes.Status500InternalServerError,
                ErrorEnvelope.Of(ErrorCode.InternalError, "An unexpected error occurred."))
        }; 
    
    logger.LogError(exception, "Request failed with {StatusCode}", statusCode);

    httpContext.Response.StatusCode = statusCode;
    await httpContext.Response.WriteAsJsonAsync(envelope, cancellationToken);
    return true; // "handled" — tells the framework not to keep propagating
  }

  private static bool IsUniqueViolation(DbUpdateException ex)
      => ex.InnerException is Npgsql.PostgresException { SqlState: "23505" };

}