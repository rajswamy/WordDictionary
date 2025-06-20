import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useQuery } from "@tanstack/react-query";
import type { SearchHistoryItem } from "@/lib/types";

interface SearchSectionProps {
  onSearch: (word: string) => void;
  currentSearch: string;
  isLoading: boolean;
}

export default function SearchSection({ onSearch, currentSearch, isLoading }: SearchSectionProps) {
  const [searchQuery, setSearchQuery] = useState(currentSearch);

  const { data: recentSearches = [] } = useQuery<SearchHistoryItem[]>({
    queryKey: ['/api/recent-searches'],
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (searchQuery.trim()) {
      onSearch(searchQuery.trim());
    }
  };

  const handleRecentSearchClick = (word: string) => {
    setSearchQuery(word);
    onSearch(word);
  };

  return (
    <div className="mb-8">
      <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-6">
        <form onSubmit={handleSubmit} className="relative">
          <div className="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
            <i className="fas fa-search text-neutral-400"></i>
          </div>
          <Input
            type="text"
            placeholder="Search for any word..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full pl-12 pr-24 py-4 text-lg border border-neutral-300 rounded-lg focus:ring-2 focus:ring-primary focus:border-transparent"
            disabled={isLoading}
          />
          <div className="absolute inset-y-0 right-0 pr-4 flex items-center">
            <Button
              type="submit"
              disabled={isLoading || !searchQuery.trim()}
              className="bg-primary text-white px-6 py-2 rounded-md hover:bg-blue-700 font-medium"
            >
              {isLoading ? "Searching..." : "Search"}
            </Button>
          </div>
        </form>
        
        {recentSearches.length > 0 && (
          <div className="mt-4">
            <p className="text-sm text-neutral-600 mb-2">Recent searches:</p>
            <div className="flex flex-wrap gap-2">
              {recentSearches.map((search) => (
                <button
                  key={search.id}
                  onClick={() => handleRecentSearchClick(search.word)}
                  className="inline-flex items-center px-3 py-1 rounded-full text-sm bg-neutral-100 text-neutral-700 hover:bg-neutral-200 transition-colors"
                >
                  {search.word}
                </button>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
