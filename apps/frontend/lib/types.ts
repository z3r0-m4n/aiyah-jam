export interface CrossingInfo {
  crossing_name: string;
  origin: string;
  destination: string;
  distance: string;
  duration_normal: string;
  duration_in_traffic: string;
  traffic_status: "light" | "moderate" | "heavy" | "no_data";
  duration_seconds: number;
  delay_minutes: number;
  timestamp: string;
}

export interface CrossingsResponse {
  crossings: CrossingInfo[];
  timestamp: string;
}

export interface ErrorResponse {
  error: string;
  message: string;
}
