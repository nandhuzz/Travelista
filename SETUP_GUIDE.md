# Travelista - Setup Guide

## Initial Setup Complete ✅

This guide will help you get the Travelista project up and running on your local machine.

## What's Been Set Up

### ✅ Completed
1. **Monorepo Structure** - PNPM workspace with Turborepo
2. **Root Configuration Files**
   - `package.json` - Root dependencies and scripts
   - `pnpm-workspace.yaml` - Workspace configuration
   - `turbo.json` - Turborepo pipeline configuration
   - `tsconfig.json` - Base TypeScript configuration
   - `.gitignore` - Git ignore rules
   - `.prettierrc` - Code formatting rules
   - `.eslintrc.js` - Linting configuration

3. **Next.js Web Application** (`apps/web/`)
   - Next.js 14 with App Router
   - TypeScript configuration
   - Tailwind CSS setup
   - Basic home page layout with:
     - Header with navigation
     - Footer
     - Hero section
     - Featured destinations
     - Popular packages
     - How it works section
     - Testimonials
   - Authentication pages:
     - Login page (`/login`)
   - React Query for server state management
   - Zustand for client state management

## Prerequisites

Before you begin, ensure you have the following installed:

- **Node.js** 18.0.0 or higher
- **pnpm** 8.0.0 or higher
- **Git**

## Installation Steps

### 1. Install Dependencies

```bash
# Install pnpm globally if you haven't already
npm install -g pnpm

# Install all dependencies
pnpm install
```

### 2. Environment Variables

Create environment files for the web app:

```bash
# Copy the example env file
cp apps/web/.env.example apps/web/.env.local
```

Edit `apps/web/.env.local` with your configuration:

```env
# App Configuration
NEXT_PUBLIC_APP_URL=http://localhost:3000
NEXT_PUBLIC_APP_NAME=Travelista

# API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

# Supabase Configuration (Get these from https://supabase.com)
NEXT_PUBLIC_SUPABASE_URL=your_supabase_url
NEXT_PUBLIC_SUPABASE_ANON_KEY=your_supabase_anon_key

# Optional: Google Maps
NEXT_PUBLIC_GOOGLE_MAPS_KEY=your_google_maps_key

# Optional: Mapbox
NEXT_PUBLIC_MAPBOX_TOKEN=your_mapbox_token
```

### 3. Run Development Server

```bash
# Run the web app
pnpm web

# Or run all apps
pnpm dev
```

The web application will be available at `http://localhost:3000`

## Available Scripts

### Root Level Scripts

```bash
# Run all apps in development mode
pnpm dev

# Build all apps
pnpm build

# Run linting
pnpm lint

# Run type checking
pnpm type-check

# Format code
pnpm format

# Clean all node_modules and build artifacts
pnpm clean
```

### Individual App Scripts

```bash
# Run specific apps
pnpm web      # Web app (port 3000)
pnpm admin    # Admin dashboard (port 3001) - Not yet implemented
pnpm agent    # Agent portal (port 3002) - Not yet implemented
pnpm driver   # Driver app (port 3003) - Not yet implemented
pnpm api      # Go API server (port 8080) - Not yet implemented
```

## Project Structure

```
travelista/
├── apps/
│   └── web/                    # Main web application
│       ├── src/
│       │   ├── app/           # Next.js App Router
│       │   │   ├── (auth)/   # Auth routes (login, register)
│       │   │   ├── layout.tsx
│       │   │   ├── page.tsx
│       │   │   └── globals.css
│       │   └── components/
│       │       ├── home/      # Home page components
│       │       ├── layouts/   # Layout components (Header, Footer)
│       │       └── providers.tsx
│       ├── public/
│       ├── package.json
│       ├── tsconfig.json
│       ├── tailwind.config.ts
│       └── next.config.js
├── packages/                   # Shared packages (To be implemented)
├── docs/                      # Documentation
├── package.json
├── pnpm-workspace.yaml
├── turbo.json
└── tsconfig.json
```

## Next Steps

### Immediate Tasks

1. **Install Dependencies**
   ```bash
   pnpm install
   ```

2. **Set Up Supabase** (for authentication)
   - Create a Supabase project at https://supabase.com
   - Get your project URL and anon key
   - Add them to `apps/web/.env.local`

3. **Run the Development Server**
   ```bash
   pnpm web
   ```

4. **Visit the Application**
   - Open http://localhost:3000 in your browser
   - You should see the home page with all sections

### To Be Implemented

1. **Authentication System**
   - Supabase integration
   - Register page
   - Password reset flow
   - Protected routes
   - User session management

2. **Shared Packages**
   - `packages/ui` - Reusable UI components
   - `packages/types` - Shared TypeScript types
   - `packages/utils` - Utility functions
   - `packages/api-client` - API client library

3. **Backend API** (Go)
   - API server setup
   - Database configuration
   - Authentication endpoints
   - Core business logic

4. **Additional Frontend Apps**
   - Admin dashboard
   - Agent portal
   - Driver application

## Troubleshooting

### TypeScript Errors

The TypeScript errors you're seeing are expected because dependencies haven't been installed yet. Run:

```bash
pnpm install
```

### Port Already in Use

If port 3000 is already in use, you can change it:

```bash
PORT=3001 pnpm web
```

### Module Not Found Errors

Make sure you're in the root directory and have run:

```bash
pnpm install
```

## Development Workflow

1. **Create a new feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**
   - Follow the existing code structure
   - Use TypeScript for type safety
   - Follow the Prettier formatting rules

3. **Test your changes**
   ```bash
   pnpm lint
   pnpm type-check
   ```

4. **Commit your changes**
   ```bash
   git add .
   git commit -m "feat: your feature description"
   ```

5. **Push and create a pull request**
   ```bash
   git push origin feature/your-feature-name
   ```

## Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Tailwind CSS Documentation](https://tailwindcss.com/docs)
- [React Query Documentation](https://tanstack.com/query/latest)
- [Supabase Documentation](https://supabase.com/docs)
- [Turborepo Documentation](https://turbo.build/repo/docs)

## Support

For questions or issues:
- Check the documentation in the `docs/` directory
- Create an issue on GitHub
- Contact the development team

---

**Happy Coding! 🚀**