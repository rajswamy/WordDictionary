export default function LoadingState() {
  return (
    <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-8">
      <div className="flex flex-col items-center justify-center space-y-4">
        <div className="animate-spin rounded-full h-12 w-12 border-4 border-primary border-t-transparent"></div>
        <p className="text-neutral-600 font-medium">Searching for definitions...</p>
      </div>
    </div>
  );
}
