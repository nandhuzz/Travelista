'use client';

import Link from 'next/link';
import { useState } from 'react';
import { Menu, X, User, Search } from 'lucide-react';

export function Header() {
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  return (
    <header className="sticky top-0 z-50 w-full border-b bg-white/95 backdrop-blur supports-[backdrop-filter]:bg-white/60">
      <div className="container mx-auto px-4">
        <div className="flex h-16 items-center justify-between">
          {/* Logo */}
          <Link href="/" className="flex items-center space-x-2">
            <span className="text-2xl font-bold text-primary-600">Travelista</span>
          </Link>

          {/* Desktop Navigation */}
          <nav className="hidden md:flex items-center space-x-8">
            <Link href="/destinations" className="text-sm font-medium hover:text-primary-600 transition-colors">
              Destinations
            </Link>
            <Link href="/packages" className="text-sm font-medium hover:text-primary-600 transition-colors">
              Packages
            </Link>
            <Link href="/experiences" className="text-sm font-medium hover:text-primary-600 transition-colors">
              Experiences
            </Link>
            <Link href="/about" className="text-sm font-medium hover:text-primary-600 transition-colors">
              About
            </Link>
          </nav>

          {/* Right Side Actions */}
          <div className="flex items-center space-x-4">
            <button className="hidden md:flex items-center justify-center w-10 h-10 rounded-full hover:bg-gray-100 transition-colors">
              <Search className="w-5 h-5" />
            </button>
            
            <Link
              href="/login"
              className="hidden md:flex items-center space-x-2 px-4 py-2 text-sm font-medium hover:text-primary-600 transition-colors"
            >
              <User className="w-4 h-4" />
              <span>Login</span>
            </Link>

            <Link
              href="/register"
              className="hidden md:inline-flex px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 transition-colors"
            >
              Sign Up
            </Link>

            {/* Mobile Menu Button */}
            <button
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              className="md:hidden flex items-center justify-center w-10 h-10 rounded-lg hover:bg-gray-100 transition-colors"
            >
              {isMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
            </button>
          </div>
        </div>

        {/* Mobile Menu */}
        {isMenuOpen && (
          <div className="md:hidden py-4 border-t">
            <nav className="flex flex-col space-y-4">
              <Link href="/destinations" className="text-sm font-medium hover:text-primary-600 transition-colors">
                Destinations
              </Link>
              <Link href="/packages" className="text-sm font-medium hover:text-primary-600 transition-colors">
                Packages
              </Link>
              <Link href="/experiences" className="text-sm font-medium hover:text-primary-600 transition-colors">
                Experiences
              </Link>
              <Link href="/about" className="text-sm font-medium hover:text-primary-600 transition-colors">
                About
              </Link>
              <div className="pt-4 border-t space-y-2">
                <Link
                  href="/login"
                  className="block w-full px-4 py-2 text-sm font-medium text-center border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
                >
                  Login
                </Link>
                <Link
                  href="/register"
                  className="block w-full px-4 py-2 text-sm font-medium text-center text-white bg-primary-600 rounded-lg hover:bg-primary-700 transition-colors"
                >
                  Sign Up
                </Link>
              </div>
            </nav>
          </div>
        )}
      </div>
    </header>
  );
}

// Made with Bob
