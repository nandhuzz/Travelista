import { Hero } from '@/components/home/hero';
import { FeaturedDestinations } from '@/components/home/featured-destinations';
import { PopularPackages } from '@/components/home/popular-packages';
import { HowItWorks } from '@/components/home/how-it-works';
import { Testimonials } from '@/components/home/testimonials';

export default function HomePage() {
  return (
    <main className="min-h-screen">
      <Hero />
      <FeaturedDestinations />
      <PopularPackages />
      <HowItWorks />
      <Testimonials />
    </main>
  );
}

// Made with Bob
