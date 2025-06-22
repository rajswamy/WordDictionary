# WordWise - Dictionary & Thesaurus Application

## Overview

WordWise is a modern dictionary and thesaurus web application built with a React frontend and Express backend. The application allows users to search for word definitions, synonyms, and antonyms using external dictionary APIs. It features a clean, responsive design with search history tracking and comprehensive word information display.

## System Architecture

### Frontend Architecture
- **Framework**: React 18 with TypeScript
- **Routing**: Wouter for client-side routing
- **State Management**: TanStack Query (React Query) for server state management
- **UI Components**: Radix UI primitives with shadcn/ui component library
- **Styling**: Tailwind CSS with custom CSS variables for theming
- **Build Tool**: Vite for development and production builds

### Backend Architecture
- **Framework**: Express.js with TypeScript
- **Runtime**: Node.js 20
- **Database**: PostgreSQL with Drizzle ORM
- **Session Management**: Built-in session handling with connect-pg-simple
- **API Integration**: External dictionary APIs (Free Dictionary API)

### Database Schema
The application uses a simple PostgreSQL schema with two main tables:
- **users**: Basic user management (id, username, password)
- **search_history**: Track user search queries (id, word, searched_at timestamp)

## Key Components

### Frontend Components
1. **SearchSection**: Handles search input and displays recent searches
2. **WordResults**: Displays comprehensive word information with tabbed interface
3. **LoadingState**: Shows loading spinner during API calls
4. **ErrorState**: Displays error messages with retry functionality
5. **UI Components**: Extensive library of reusable components from shadcn/ui

### Backend Components
1. **Routes**: API endpoints for word definitions and thesaurus data
2. **Storage**: Abstracted storage layer with in-memory fallback
3. **Vite Integration**: Development server setup with HMR support

### External APIs
- **Free Dictionary API**: Primary source for word definitions, pronunciations, and examples
- **Thesaurus Integration**: Planned integration for synonyms and antonyms

## Data Flow

1. **User Search**: User enters a word in the search interface
2. **API Request**: Frontend sends request to `/api/word/:word` endpoint
3. **External API Call**: Backend fetches data from Free Dictionary API
4. **Search History**: Backend stores search query in database
5. **Response**: Frontend receives and displays word definition data
6. **State Management**: TanStack Query handles caching and state updates

## External Dependencies

### Frontend Dependencies
- React ecosystem (React, React DOM, React Router via Wouter)
- TanStack Query for server state management
- Radix UI primitives for accessible components
- Tailwind CSS for styling
- React Hook Form with Zod for form validation
- Various utility libraries (clsx, class-variance-authority, date-fns)

### Backend Dependencies
- Express.js web framework
- Drizzle ORM with PostgreSQL driver (@neondatabase/serverless)
- Session management (connect-pg-simple)
- TypeScript support (tsx for development)
- Build tools (esbuild for production)

### Development Dependencies
- Vite with React plugin
- Replit-specific plugins for development environment
- PostCSS and Autoprefixer for CSS processing

## Deployment Strategy

### Development Environment
- **Command**: `npm run dev`
- **Server**: TSX for TypeScript execution
- **Hot Reloading**: Vite HMR for frontend, nodemon-like behavior for backend
- **Port**: 5000 (configured in .replit)

### Production Build
- **Frontend**: Vite builds to `dist/public`
- **Backend**: esbuild bundles server to `dist/index.js`
- **Command**: `npm run build` followed by `npm run start`
- **Target**: Replit autoscale deployment

### Database
- **Development**: PostgreSQL 16 module in Replit
- **Production**: Configured via DATABASE_URL environment variable
- **Migrations**: Drizzle Kit for schema management (`npm run db:push`)

## Changelog

- June 20, 2025: Initial setup and project architecture
- June 20, 2025: Successfully implemented complete vocabulary web application with:
  - Dictionary API integration (Free Dictionary API)
  - Thesaurus functionality with synonyms and antonyms
  - Tabbed interface for definitions, synonyms, antonyms, and examples
  - Search history tracking with recent searches display
  - Responsive UI with proper error handling and loading states
  - Fixed API URL construction and data display issues

## Recent Changes

### Completed Features (June 20, 2025)
- ✅ Word search with comprehensive definitions
- ✅ Synonyms and antonyms display (both in tabs and main view)
- ✅ Search history functionality
- ✅ Tabbed interface for organized content display
- ✅ Etymology and word origin information
- ✅ Pronunciation guides and phonetic information
- ✅ Responsive design with proper styling
- ✅ Error handling for word not found scenarios

### Technical Fixes Applied
- Fixed query key construction for TanStack Query
- Resolved JSX syntax errors in component rendering
- Implemented proper data flow from API to frontend display
- Added TypeScript compatibility fixes for Set operations

## User Preferences

Preferred communication style: Simple, everyday language.