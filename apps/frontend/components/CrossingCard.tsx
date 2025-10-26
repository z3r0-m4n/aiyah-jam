import { CrossingInfo } from "@/lib/types";

interface CrossingCardProps {
  crossing: CrossingInfo;
}

const trafficStatusColors = {
  light: "bg-green-100 text-green-800 border-green-300",
  moderate: "bg-yellow-100 text-yellow-800 border-yellow-300",
  heavy: "bg-orange-100 text-orange-800 border-orange-300",
  no_data: "bg-red-100 text-red-800 border-red-300",
};

const trafficStatusLabels = {
  light: "Light Traffic",
  moderate: "Moderate Traffic",
  heavy: "Heavy Traffic",
  no_data: "No Data",
};

export default function CrossingCard({ crossing }: CrossingCardProps) {
  const statusColor = trafficStatusColors[crossing.traffic_status];
  const statusLabel = trafficStatusLabels[crossing.traffic_status];

  // Determine direction arrow
  const isSGtoMY = crossing.origin.includes("Singapore") && crossing.destination.includes("Malaysia");
  const direction = isSGtoMY ? "🇸🇬 → 🇲🇾" : "🇲🇾 → 🇸🇬";

  return (
    <div className="border border-gray-300 rounded-lg p-6 shadow-md hover:shadow-lg transition-shadow bg-white dark:bg-gray-800 dark:border-gray-700">
      <div className="flex justify-between items-start mb-4">
        <div>
          <h3 className="text-xl font-bold text-gray-900 dark:text-white">
            {crossing.crossing_name}
          </h3>
          <p className="text-sm text-gray-600 dark:text-gray-400 mt-1">
            {direction}
          </p>
        </div>
        <span
          className={`px-3 py-1 rounded-full text-sm font-semibold border ${statusColor}`}
        >
          {statusLabel}
        </span>
      </div>

      <div className="grid grid-cols-2 gap-4 mb-4">
        <div>
          <p className="text-sm text-gray-600 dark:text-gray-400">From</p>
          <p className="font-medium text-gray-900 dark:text-white">
            {crossing.origin.split(",")[0]}
          </p>
        </div>
        <div>
          <p className="text-sm text-gray-600 dark:text-gray-400">To</p>
          <p className="font-medium text-gray-900 dark:text-white">
            {crossing.destination.split(",")[0]}
          </p>
        </div>
      </div>

      <div className="grid grid-cols-3 gap-4 pt-4 border-t border-gray-200 dark:border-gray-700">
        <div>
          <p className="text-xs text-gray-500 dark:text-gray-400 mb-1">
            Current Duration
          </p>
          <p className="text-lg font-bold text-gray-900 dark:text-white">
            {crossing.duration_in_traffic}
          </p>
        </div>
        <div>
          <p className="text-xs text-gray-500 dark:text-gray-400 mb-1">
            Delay
          </p>
          <p className="text-lg font-bold text-gray-900 dark:text-white">
            {crossing.delay_minutes > 0
              ? `+${crossing.delay_minutes} min`
              : "None"}
          </p>
        </div>
      </div>

      <p className="text-xs text-gray-400 dark:text-gray-500 mt-4">
        Updated: {new Date(crossing.timestamp).toLocaleTimeString()}
      </p>
    </div>
  );
}
