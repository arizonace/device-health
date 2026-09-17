package com.arizonaedwards.practice.devicehealth.api.dto;

public record ApiError(
  String code,
  String message
) 
{ }
