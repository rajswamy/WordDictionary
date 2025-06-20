import { users, searchHistory, type User, type InsertUser, type SearchHistory, type InsertSearchHistory } from "@shared/schema";

export interface IStorage {
  getUser(id: number): Promise<User | undefined>;
  getUserByUsername(username: string): Promise<User | undefined>;
  createUser(user: InsertUser): Promise<User>;
  addSearchHistory(search: InsertSearchHistory): Promise<SearchHistory>;
  getRecentSearches(limit?: number): Promise<SearchHistory[]>;
}

export class MemStorage implements IStorage {
  private users: Map<number, User>;
  private searchHistoryList: SearchHistory[];
  private currentUserId: number;
  private currentSearchId: number;

  constructor() {
    this.users = new Map();
    this.searchHistoryList = [];
    this.currentUserId = 1;
    this.currentSearchId = 1;
  }

  async getUser(id: number): Promise<User | undefined> {
    return this.users.get(id);
  }

  async getUserByUsername(username: string): Promise<User | undefined> {
    return Array.from(this.users.values()).find(
      (user) => user.username === username,
    );
  }

  async createUser(insertUser: InsertUser): Promise<User> {
    const id = this.currentUserId++;
    const user: User = { ...insertUser, id };
    this.users.set(id, user);
    return user;
  }

  async addSearchHistory(search: InsertSearchHistory): Promise<SearchHistory> {
    const id = this.currentSearchId++;
    const searchRecord: SearchHistory = {
      id,
      word: search.word,
      searchedAt: new Date(),
    };
    
    // Remove existing entry for this word to avoid duplicates
    this.searchHistoryList = this.searchHistoryList.filter(s => s.word.toLowerCase() !== search.word.toLowerCase());
    
    // Add to beginning of array
    this.searchHistoryList.unshift(searchRecord);
    
    // Keep only last 20 searches
    this.searchHistoryList = this.searchHistoryList.slice(0, 20);
    
    return searchRecord;
  }

  async getRecentSearches(limit: number = 5): Promise<SearchHistory[]> {
    return this.searchHistoryList.slice(0, limit);
  }
}

export const storage = new MemStorage();
