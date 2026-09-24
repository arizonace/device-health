using DeviceHealth.Application;
using DeviceHealth.Domain;
using Microsoft.AspNetCore.Mvc;

namespace DeviceHealth.Api.Controllers;

[ApiController]
[Route("health")]
public class ServiceHealthController : ControllerBase
{
    private readonly IDeviceHealthService service;

    public ServiceHealthController(IDeviceHealthService service)
    {
        this.service = service;
    }

    [HttpGet]
    public async Task<ActionResult<ServiceHealth>> Get()
    {
        var health = await service.GetServiceHealth();
        return health.Status == ServiceHealth.ServiceStatus.Degraded
            ? StatusCode(StatusCodes.Status503ServiceUnavailable, health)
            : Ok(health);
    }

}