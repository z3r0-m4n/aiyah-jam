import { CrossingInfo, CrossingsResponse } from "./types";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function getAllCrossings(): Promise<CrossingInfo[]> {
  const response = await fetch(`${API_URL}/api/v1/crossings`, {
    next: { revalidate: 60 }, // Cache for 60 seconds
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch crossings: ${response.statusText}`);
  }

  const data: CrossingsResponse = await response.json();
  return data.crossings;
}

export async function getCauseway(
  direction: "sg-to-my" | "my-to-sg" = "sg-to-my"
): Promise<CrossingInfo> {
  const response = await fetch(
    `${API_URL}/api/v1/crossings/causeway?direction=${direction}`,
    {
      next: { revalidate: 60 },
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to fetch Causeway data: ${response.statusText}`);
  }

  return response.json();
}

export async function getTuas(
  direction: "sg-to-my" | "my-to-sg" = "sg-to-my"
): Promise<CrossingInfo> {
  const response = await fetch(
    `${API_URL}/api/v1/crossings/tuas?direction=${direction}`,
    {
      next: { revalidate: 60 },
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to fetch Tuas data: ${response.statusText}`);
  }

  return response.json();
}
