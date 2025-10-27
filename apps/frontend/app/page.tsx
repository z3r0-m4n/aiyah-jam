import { getAllCrossings } from "@/lib/api";
import CrossingCard from "@/components/CrossingCard";
import AutoRefresh from "@/components/AutoRefresh";

export const revalidate = 60; // Revalidate every 60 seconds

export default async function Home() {
  let crossings;
  let error;

  try {
    crossings = await getAllCrossings();
  } catch (e) {
    error = e instanceof Error ? e.message : "Failed to fetch crossing data";
  }

  return (
    <main className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 dark:from-gray-900 dark:to-gray-800">
      <AutoRefresh interval={60000} />
      <div className="container mx-auto px-4 py-8">
        <div className="max-w-6xl mx-auto">
          {/* Header */}
          <div className="text-center mb-8">
            <h1 className="text-4xl md:text-5xl font-bold text-gray-900 dark:text-white mb-4">
              Aiyah Jam!
            </h1>
            <p className="text-lg text-gray-600 dark:text-gray-300 mb-6">
              Real-time traffic information for Singapore - Malaysia checkpoints
            </p>
          </div>

          {/* Error State */}
          {error && (
            <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg mb-6">
              <p className="font-bold">Error</p>
              <p>{error}</p>
              <p className="text-sm mt-2">
                Make sure the API server is running on{" "}
                {process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"}
              </p>
            </div>
          )}

          {/* Crossings Grid */}
          {crossings && crossings.length > 0 && (
            <div className="grid md:grid-cols-2 gap-6">
              {crossings.map((crossing, index) => (
                <CrossingCard key={index} crossing={crossing} />
              ))}
            </div>
          )}

          {/* Loading State */}
          {!crossings && !error && (
            <div className="text-center py-12">
              <p className="text-gray-600 dark:text-gray-400">
                Loading crossing data...
              </p>
            </div>
          )}

          {/* Info Footer */}
          <div className="mt-12 text-center text-sm text-gray-500 dark:text-gray-400">
            <p className="mt-2">
              Powered by Google Maps Routes API
            </p>
          </div>
        </div>
      </div>
    </main>
  );
}
