import { Button } from "@/components/ui/button";

interface ErrorStateProps {
  message?: string;
  onRetry?: () => void;
}

export default function ErrorState({ message = "Word Not Found", onRetry }: ErrorStateProps) {
  return (
    <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-8">
      <div className="flex flex-col items-center justify-center space-y-4">
        <div className="w-16 h-16 bg-accent bg-opacity-10 rounded-full flex items-center justify-center">
          <i className="fas fa-exclamation-triangle text-accent text-2xl"></i>
        </div>
        <div className="text-center">
          <h3 className="text-lg font-semibold text-neutral-900 mb-2">{message}</h3>
          <p className="text-neutral-600 mb-4">
            We couldn't find any definitions for this word. Please check your spelling or try a different word.
          </p>
          {onRetry && (
            <Button onClick={onRetry} className="bg-primary text-white hover:bg-blue-700">
              Try Again
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}
