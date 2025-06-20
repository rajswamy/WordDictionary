export interface WordDefinition {
  word: string;
  phonetic?: string;
  phonetics?: Array<{
    text?: string;
    audio?: string;
  }>;
  origin?: string;
  meanings: Array<{
    partOfSpeech: string;
    definitions: Array<{
      definition: string;
      example?: string;
      synonyms?: string[];
      antonyms?: string[];
    }>;
    synonyms?: string[];
    antonyms?: string[];
  }>;
}

export interface ThesaurusData {
  word: string;
  synonyms: string[];
  antonyms: string[];
}

export interface SearchHistoryItem {
  id: number;
  word: string;
  searchedAt: string;
}

export type TabType = 'definitions' | 'synonyms' | 'antonyms' | 'examples';
