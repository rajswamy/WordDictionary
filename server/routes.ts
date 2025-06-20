import type { Express } from "express";
import { createServer, type Server } from "http";
import { storage } from "./storage";
import { insertSearchHistorySchema } from "@shared/schema";
import { z } from "zod";

export async function registerRoutes(app: Express): Promise<Server> {
  
  // Get word definition from Free Dictionary API
  app.get("/api/word/:word", async (req, res) => {
    try {
      const word = req.params.word.toLowerCase().trim();
      
      if (!word) {
        return res.status(400).json({ error: "Word parameter is required" });
      }

      // Fetch from Free Dictionary API
      const response = await fetch(`https://api.dictionaryapi.dev/api/v2/entries/en/${encodeURIComponent(word)}`);
      
      if (!response.ok) {
        if (response.status === 404) {
          return res.status(404).json({ error: "Word not found" });
        }
        throw new Error(`Dictionary API error: ${response.status}`);
      }

      const data = await response.json();
      
      // Add to search history
      await storage.addSearchHistory({ word });
      
      res.json(data);
    } catch (error) {
      console.error("Error fetching word definition:", error);
      res.status(500).json({ error: "Failed to fetch word definition" });
    }
  });

  // Get synonyms and antonyms from a thesaurus API
  app.get("/api/thesaurus/:word", async (req, res) => {
    try {
      const word = req.params.word.toLowerCase().trim();
      
      if (!word) {
        return res.status(400).json({ error: "Word parameter is required" });
      }

      // Use WordsAPI as fallback or implement with multiple APIs
      // For now, we'll extract synonyms/antonyms from the dictionary API response
      const response = await fetch(`https://api.dictionaryapi.dev/api/v2/entries/en/${encodeURIComponent(word)}`);
      
      if (!response.ok) {
        return res.status(404).json({ error: "Word not found" });
      }

      const data = await response.json();
      
      // Extract synonyms and antonyms from the dictionary data
      const synonyms: string[] = [];
      const antonyms: string[] = [];
      
      if (Array.isArray(data)) {
        data.forEach((entry: any) => {
          if (entry.meanings) {
            entry.meanings.forEach((meaning: any) => {
              if (meaning.synonyms) {
                synonyms.push(...meaning.synonyms);
              }
              if (meaning.antonyms) {
                antonyms.push(...meaning.antonyms);
              }
            });
          }
        });
      }

      res.json({
        word,
        synonyms: Array.from(new Set(synonyms)), // Remove duplicates
        antonyms: Array.from(new Set(antonyms))   // Remove duplicates
      });
    } catch (error) {
      console.error("Error fetching thesaurus data:", error);
      res.status(500).json({ error: "Failed to fetch thesaurus data" });
    }
  });

  // Get recent searches
  app.get("/api/recent-searches", async (req, res) => {
    try {
      const limit = parseInt(req.query.limit as string) || 5;
      const recentSearches = await storage.getRecentSearches(limit);
      res.json(recentSearches);
    } catch (error) {
      console.error("Error fetching recent searches:", error);
      res.status(500).json({ error: "Failed to fetch recent searches" });
    }
  });

  const httpServer = createServer(app);
  return httpServer;
}
