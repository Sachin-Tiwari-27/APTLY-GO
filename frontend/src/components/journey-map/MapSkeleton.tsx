export function MapSkeleton() {
  return (
    <div className="h-screen w-screen bg-gray-950 flex items-center justify-center">
      <div className="flex flex-col items-center gap-4">
        <div className="w-16 h-16 border-4 border-brand-500 border-t-transparent rounded-full animate-spin" />
        <p className="text-gray-400 animate-pulse">Loading your journey map…</p>
      </div>
    </div>
  );
}
