package com.arizonaedwards.practice.devicehealth.api.dto;

import java.util.List;

public record DeviceReadingsResponse(
  String device,
  List<ReadingResponse> readings 
) { }
