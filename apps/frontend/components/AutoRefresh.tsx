"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

interface AutoRefreshProps {
  interval?: number; // in milliseconds, default 60000 (60 seconds)
}

export default function AutoRefresh({ interval = 60000 }: AutoRefreshProps) {
  const router = useRouter();

  useEffect(() => {
    const refreshInterval = setInterval(() => {
      router.refresh();
    }, interval);

    return () => clearInterval(refreshInterval);
  }, [interval, router]);

  return null; // No UI, just background functionality
}
