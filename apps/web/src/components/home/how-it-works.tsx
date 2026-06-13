import { Search, Calendar, CreditCard, Plane } from 'lucide-react';

export function HowItWorks() {
  const steps = [
    {
      icon: Search,
      title: 'Search Destinations',
      description: 'Browse through our curated list of amazing destinations worldwide',
    },
    {
      icon: Calendar,
      title: 'Choose Your Dates',
      description: 'Select your preferred travel dates and customize your itinerary',
    },
    {
      icon: CreditCard,
      title: 'Book & Pay',
      description: 'Secure your booking with our safe and easy payment process',
    },
    {
      icon: Plane,
      title: 'Start Your Journey',
      description: 'Pack your bags and get ready for an unforgettable adventure',
    },
  ];

  return (
    <section className="py-16 bg-gray-50">
      <div className="container mx-auto px-4">
        <div className="text-center mb-12">
          <h2 className="text-3xl md:text-4xl font-bold mb-4">How It Works</h2>
          <p className="text-gray-600 max-w-2xl mx-auto">
            Book your dream vacation in just four simple steps
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
          {steps.map((step, index) => {
            const Icon = step.icon;
            return (
              <div key={index} className="text-center">
                <div className="relative inline-block mb-4">
                  <div className="w-20 h-20 bg-primary-100 rounded-full flex items-center justify-center">
                    <Icon className="w-10 h-10 text-primary-600" />
                  </div>
                  <div className="absolute -top-2 -right-2 w-8 h-8 bg-primary-600 text-white rounded-full flex items-center justify-center font-bold text-sm">
                    {index + 1}
                  </div>
                </div>
                <h3 className="text-xl font-bold mb-2">{step.title}</h3>
                <p className="text-gray-600">{step.description}</p>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}

// Made with Bob
