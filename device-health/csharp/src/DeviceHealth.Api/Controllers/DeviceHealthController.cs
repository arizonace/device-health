using DeviceHealth.Application;
using DeviceHealth.Domain;
using Microsoft.AspNetCore.Mvc;

namespace DeviceHealth.Api.Controllers;

[ApiController]
[Route("devices")]
public class DeviceHealthController : ControllerBase
{
    private readonly IDeviceHealthService service;

    public DeviceHealthController(IDeviceHealthService service)
    {
        this.service = service;
    }

    public record RecordReadingRequest(double Value);    

    [HttpPost("{deviceName}/readings")]
    public async Task<ActionResult<Reading>> RecordReading(string deviceName, [FromBody] RecordReadingRequest request)
    {
        var submission = new ReadingSubmission(new DeviceName(deviceName), request.Value);
        var reading = await service.RecordDeviceReading(submission);
        return StatusCode(StatusCodes.Status201Created, reading);
    }

    [HttpGet("{deviceName}/health")]
    public async Task<ActionResult<DeviceHealthResult>> GetHealth(string deviceName)
    {
        var result = await service.GetDeviceHealth(new DeviceName(deviceName));
        return Ok(result);
    }

    [HttpGet("{deviceName}/reading")]
    public async Task<ActionResult<Reading>> GetCurrentReading(string deviceName)
    {
        var reading = await service.GetCurrentReading(new DeviceName(deviceName));
        return Ok(reading);
    }

    public record ReadingsRangeResponse(IReadOnlyList<Reading> Readings); 

    [HttpGet("{deviceName}/readings")]
    public async Task<ActionResult<ReadingsRangeResponse>> GetRange(
        string deviceName, [FromQuery] DateTimeOffset fromInclusive, [FromQuery] DateTimeOffset toInclusive)
    {
        var readings = await service.GetReadingsRange(new DeviceName(deviceName), new TimestampRange(fromInclusive, toInclusive));
        return Ok(new ReadingsRangeResponse(readings));
    }    
}