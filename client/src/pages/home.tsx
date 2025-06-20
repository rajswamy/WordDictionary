import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import SearchSection from "@/components/search-section";
import WordResults from "@/components/word-results";
import LoadingState from "@/components/loading-state";
import ErrorState from "@/components/error-state";
import type { WordDefinition } from "@/lib/types";

export default function Home() {
  const [searchWord, setSearchWord] = useState("");

  const { data: wordData, isLoading, error, refetch } = useQuery<WordDefinition[]>({
    queryKey: [`/api/word/${searchWord}`],
    enabled: !!searchWord,
  });

  const handleSearch = (word: string) => {
    setSearchWord(word);
  };

  const handleRetry = () => {
    refetch();
  };

  return (
    <div className="min-h-screen bg-neutral-50 text-neutral-800">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-neutral-200 sticky top-0 z-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            <div className="flex items-center space-x-3">
              <div className="w-10 h-10 bg-primary rounded-lg flex items-center justify-center">
                <i className="fas fa-book text-white text-lg"></i>
              </div>
              <div>
                <h1 className="text-xl font-semibold text-neutral-900">WordWise</h1>
                <p className="text-xs text-neutral-600">Dictionary & Thesaurus</p>
              </div>
            </div>
            <div className="flex items-center space-x-4">
              <button className="p-2 rounded-lg hover:bg-neutral-100 transition-colors">
                <i className="fas fa-history text-neutral-600"></i>
              </button>
              <button className="p-2 rounded-lg hover:bg-neutral-100 transition-colors">
                <i className="fas fa-cog text-neutral-600"></i>
              </button>
            </div>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <SearchSection 
          onSearch={handleSearch} 
          currentSearch={searchWord}
          isLoading={isLoading}
        />

        {/* Results Section */}
        {isLoading && <LoadingState />}
        
        {error && (
          <ErrorState 
            message={error instanceof Error ? error.message : "An error occurred"}
            onRetry={handleRetry}
          />
        )}
        
        {wordData && !isLoading && !error && (
          <WordResults word={searchWord} wordData={wordData} />
        )}
      </main>

      {/* Footer */}
      <footer className="bg-white border-t border-neutral-200 mt-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
            <div className="col-span-1 md:col-span-2">
              <div className="flex items-center space-x-3 mb-4">
                <div className="w-8 h-8 bg-primary rounded-lg flex items-center justify-center">
                  <i className="fas fa-book text-white"></i>
                </div>
                <span className="text-lg font-semibold text-neutral-900">WordWise</span>
              </div>
              <p className="text-neutral-600 text-sm leading-relaxed">
                Your comprehensive dictionary and thesaurus companion. Discover meanings, synonyms, antonyms, and word origins all in one place.
              </p>
            </div>
            <div>
              <h4 className="font-semibold text-neutral-900 mb-3">Features</h4>
              <ul className="space-y-2 text-sm text-neutral-600">
                <li>Word Definitions</li>
                <li>Synonyms & Antonyms</li>
                <li>Pronunciation Guide</li>
                <li>Etymology & Origins</li>
              </ul>
            </div>
            <div>
              <h4 className="font-semibold text-neutral-900 mb-3">Support</h4>
              <ul className="space-y-2 text-sm text-neutral-600">
                <li>Help Center</li>
                <li>Contact Us</li>
                <li>Privacy Policy</li>
                <li>Terms of Service</li>
              </ul>
            </div>
          </div>
          <div className="border-t border-neutral-200 mt-8 pt-6">
            <p className="text-center text-sm text-neutral-500">
              © 2024 WordWise. All rights reserved. Powered by comprehensive dictionary APIs.
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
}
