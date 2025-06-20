import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import type { WordDefinition, ThesaurusData, TabType } from "@/lib/types";

interface WordResultsProps {
  word: string;
  wordData: WordDefinition[];
}

export default function WordResults({ word, wordData }: WordResultsProps) {
  const [activeTab, setActiveTab] = useState<TabType>('definitions');

  const { data: thesaurusData } = useQuery<ThesaurusData>({
    queryKey: [`/api/thesaurus/${word}`],
    enabled: !!word,
  });



  if (!wordData || wordData.length === 0) {
    return null;
  }

  const firstEntry = wordData[0];
  const allDefinitions = wordData.flatMap(entry => 
    entry.meanings.flatMap(meaning => 
      meaning.definitions.map(def => ({
        ...def,
        partOfSpeech: meaning.partOfSpeech
      }))
    )
  );

  const allSynonyms = Array.from(new Set([
    ...(thesaurusData?.synonyms || []),
    ...wordData.flatMap(entry => 
      entry.meanings.flatMap(meaning => meaning.synonyms || [])
    )
  ]));

  const allAntonyms = Array.from(new Set([
    ...(thesaurusData?.antonyms || []),
    ...wordData.flatMap(entry => 
      entry.meanings.flatMap(meaning => meaning.antonyms || [])
    )
  ]));

  const allExamples = allDefinitions
    .filter(def => def.example)
    .map(def => def.example!);



  const renderTabContent = () => {
    switch (activeTab) {
      case 'definitions':
        return (
          <div className="space-y-4">
            {allDefinitions.map((definition, index) => (
              <div key={index} className="border-l-4 border-primary pl-4 py-2">
                <div className="flex items-start justify-between mb-2">
                  <span className="inline-block bg-primary text-white text-xs px-2 py-1 rounded font-medium">
                    {index + 1}
                  </span>
                  <span className="bg-secondary text-white px-2 py-1 rounded text-xs font-medium ml-2">
                    {definition.partOfSpeech}
                  </span>
                </div>
                <p className="text-neutral-800 leading-relaxed mb-2">
                  {definition.definition}
                </p>
                {definition.example && (
                  <p className="text-sm text-neutral-600 italic">
                    "{definition.example}"
                  </p>
                )}
              </div>
            ))}
          </div>
        );

      case 'synonyms':
        return (
          <div>
            {allSynonyms.length > 0 ? (
              <div className="flex flex-wrap gap-2">
                {allSynonyms.map((synonym, index) => (
                  <span
                    key={index}
                    className="inline-flex items-center px-3 py-2 rounded-lg bg-secondary bg-opacity-10 text-secondary font-medium hover:bg-opacity-20 cursor-pointer transition-colors"
                  >
                    {synonym}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-neutral-600">No synonyms found for this word.</p>
            )}
          </div>
        );

      case 'antonyms':
        return (
          <div>
            {allAntonyms.length > 0 ? (
              <div className="flex flex-wrap gap-2">
                {allAntonyms.map((antonym, index) => (
                  <span
                    key={index}
                    className="inline-flex items-center px-3 py-2 rounded-lg bg-accent bg-opacity-10 text-accent font-medium hover:bg-opacity-20 cursor-pointer transition-colors"
                  >
                    {antonym}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-neutral-600">No antonyms found for this word.</p>
            )}
          </div>
        );

      case 'examples':
        return (
          <div>
            {allExamples.length > 0 ? (
              <div className="space-y-3">
                {allExamples.map((example, index) => (
                  <div key={index} className="bg-neutral-50 rounded-lg p-4">
                    <p className="text-neutral-700 italic">"{example}"</p>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-neutral-600">No examples found for this word.</p>
            )}
          </div>
        );

      default:
        return null;
    }
  };

  return (
    <div className="space-y-6">
      {/* Word Header Card */}
      <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-6">
        <div className="flex items-start justify-between mb-4">
          <div>
            <h2 className="text-3xl font-bold text-neutral-900 mb-2 capitalize">
              {firstEntry.word}
            </h2>
            <div className="flex items-center gap-4 text-sm text-neutral-600">
              {firstEntry.phonetic && (
                <span className="flex items-center gap-1">
                  <i className="fas fa-volume-up"></i>
                  <span>{firstEntry.phonetic}</span>
                </span>
              )}
              {firstEntry.meanings[0] && (
                <span className="bg-secondary text-white px-2 py-1 rounded text-xs font-medium capitalize">
                  {firstEntry.meanings[0].partOfSpeech}
                </span>
              )}
            </div>
          </div>
          <Button variant="ghost" size="sm" className="p-2">
            <i className="far fa-heart text-neutral-400 hover:text-accent"></i>
          </Button>
        </div>
        
        {/* Word Stats */}
        <div className="grid grid-cols-3 gap-4 pt-4 border-t border-neutral-200">
          <div className="text-center cursor-pointer hover:bg-neutral-50 rounded-lg p-2" onClick={() => setActiveTab('definitions')}>
            <div className="text-2xl font-semibold text-primary">{allDefinitions.length}</div>
            <div className="text-sm text-neutral-600">Definitions</div>
          </div>
          <div className="text-center cursor-pointer hover:bg-neutral-50 rounded-lg p-2" onClick={() => setActiveTab('synonyms')}>
            <div className="text-2xl font-semibold text-secondary">{allSynonyms.length}</div>
            <div className="text-sm text-neutral-600">Synonyms</div>
          </div>
          <div className="text-center cursor-pointer hover:bg-neutral-50 rounded-lg p-2" onClick={() => setActiveTab('antonyms')}>
            <div className="text-2xl font-semibold text-accent">{allAntonyms.length}</div>
            <div className="text-sm text-neutral-600">Antonyms</div>
          </div>
        </div>
      </div>

      {/* Navigation Tabs */}
      <div className="bg-white rounded-xl shadow-sm border border-neutral-200">
        <div className="border-b border-neutral-200">
          <nav className="flex space-x-8 px-6">
            {(['definitions', 'synonyms', 'antonyms', 'examples'] as TabType[]).map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`py-4 px-1 border-b-2 font-medium text-sm focus:outline-none transition-colors capitalize ${
                  activeTab === tab
                    ? 'border-primary text-primary'
                    : 'border-transparent text-neutral-500 hover:text-neutral-700'
                }`}
              >
                {tab}
              </button>
            ))}
          </nav>
        </div>

        {/* Tab Content */}
        <div className="p-6">
          {renderTabContent()}
        </div>
      </div>

      {/* Quick Preview - Synonyms & Antonyms */}
      {(allSynonyms.length > 0 || allAntonyms.length > 0) && (
        <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-6">
          <h3 className="text-lg font-semibold text-neutral-900 mb-4 flex items-center gap-2">
            <i className="fas fa-link text-secondary"></i>
            Quick Preview - Synonyms & Antonyms
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <h4 className="font-medium text-neutral-800 mb-3 flex items-center justify-between">
                Similar Words
                {allSynonyms.length > 6 && (
                  <button 
                    onClick={() => setActiveTab('synonyms')}
                    className="text-sm text-secondary hover:text-secondary-dark"
                  >
                    View all {allSynonyms.length}
                  </button>
                )}
              </h4>
              <div className="flex flex-wrap gap-2">
                {allSynonyms.slice(0, 6).map((synonym, index) => (
                  <span
                    key={index}
                    className="inline-flex items-center px-3 py-2 rounded-lg bg-secondary bg-opacity-10 text-secondary font-medium hover:bg-opacity-20 cursor-pointer transition-colors"
                  >
                    {synonym}
                  </span>
                ))}
                {allSynonyms.length === 0 && (
                  <p className="text-neutral-500 text-sm">No synonyms available</p>
                )}
              </div>
            </div>
            <div>
              <h4 className="font-medium text-neutral-800 mb-3 flex items-center justify-between">
                Opposite Words
                {allAntonyms.length > 5 && (
                  <button 
                    onClick={() => setActiveTab('antonyms')}
                    className="text-sm text-accent hover:text-accent-dark"
                  >
                    View all {allAntonyms.length}
                  </button>
                )}
              </h4>
              <div className="flex flex-wrap gap-2">
                {allAntonyms.slice(0, 5).map((antonym, index) => (
                  <span
                    key={index}
                    className="inline-flex items-center px-3 py-2 rounded-lg bg-accent bg-opacity-10 text-accent font-medium hover:bg-opacity-20 cursor-pointer transition-colors"
                  >
                    {antonym}
                  </span>
                ))}
                {allAntonyms.length === 0 && (
                  <p className="text-neutral-500 text-sm">No antonyms available</p>
                )}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Word Origin & Etymology */}
      {firstEntry.origin && (
        <div className="bg-white rounded-xl shadow-sm border border-neutral-200 p-6">
          <h3 className="text-lg font-semibold text-neutral-900 mb-4 flex items-center gap-2">
            <i className="fas fa-history text-primary"></i>
            Word Origin & Etymology
          </h3>
          <div className="bg-neutral-50 rounded-lg p-4">
            <p className="text-neutral-700 leading-relaxed">
              {firstEntry.origin}
            </p>
          </div>
        </div>
      )}
    </div>
  );
}
