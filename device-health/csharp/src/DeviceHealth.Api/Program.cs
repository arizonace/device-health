using DeviceHealth.Api;
using DeviceHealth.Application;
using DeviceHealth.Domain;
using DeviceHealth.Infrastructure;
using DeviceHealth.Infrastructure.Persistence;
using Microsoft.EntityFrameworkCore;

var builder = WebApplication.CreateBuilder(args);

// Persistence
builder.Services.AddDbContext<DeviceHealthDbContext>(options =>
    options.UseNpgsql(builder.Configuration.GetConnectionString("DeviceHealth")));

// Application layer
builder.Services.AddScoped<IReadingRepository, PostgreSqlReadingRepository>();
builder.Services.AddScoped<IDeviceHealthService, DeviceHealthService>();
builder.Services.AddSingleton<HealthEvaluator>();

// Cross-cutting
builder.Services.AddSingleton(TimeProvider.System);
builder.Services.AddSingleton<ILiveSettingsProvider, ProfileConfOperatingSettings>();

// API plumbing
builder.Services.AddControllers();
builder.Services.AddExceptionHandler<ApiExceptionHandler>();
builder.Services.AddProblemDetails();

var app = builder.Build();

app.UseExceptionHandler();
app.MapControllers();

app.Run();
