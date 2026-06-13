import { Star, Clock, Users } from 'lucide-react';

export function PopularPackages() {
  const packages = [
    {
      id: 1,
      title: '7 Days in Paris',
      price: 1299,
      duration: '7 days',
      groupSize: '2-8 people',
      rating: 4.8,
      reviews: 124,
      image: 'https://images.unsplash.com/photo-1502602898657-3e91760cbb34?w=800',
    },
    {
      id: 2,
      title: 'Tokyo Adventure',
      price: 1599,
      duration: '10 days',
      groupSize: '2-6 people',
      rating: 4.9,
      reviews: 98,
      image: 'https://images.unsplash.com/photo-1540959733332-eab4deabeeaf?w=800',
    },
    {
      id: 3,
      title: 'Bali Retreat',
      price: 899,
      duration: '5 days',
      groupSize: '2-10 people',
      rating: 4.7,
      reviews: 156,
      image: 'https://images.unsplash.com/photo-1537996194471-e657df975ab4?w=800',
    },
  ];

  return (
    <section className="py-16">
      <div className="container mx-auto px-4">
        <div className="text-center mb-12">
          <h2 className="text-3xl md:text-4xl font-bold mb-4">Popular Packages</h2>
          <p className="text-gray-600 max-w-2xl mx-auto">
            Discover our most loved travel packages curated by experts
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
          {packages.map((pkg) => (
            <div key={pkg.id} className="bg-white rounded-lg shadow-lg overflow-hidden hover:shadow-xl transition-shadow">
              <div className="relative h-48">
                <img src={pkg.image} alt={pkg.title} className="w-full h-full object-cover" />
                <div className="absolute top-4 right-4 bg-white px-3 py-1 rounded-full text-sm font-semibold">
                  ${pkg.price}
                </div>
              </div>
              
              <div className="p-6">
                <h3 className="text-xl font-bold mb-2">{pkg.title}</h3>
                
                <div className="flex items-center space-x-4 text-sm text-gray-600 mb-4">
                  <div className="flex items-center space-x-1">
                    <Clock className="w-4 h-4" />
                    <span>{pkg.duration}</span>
                  </div>
                  <div className="flex items-center space-x-1">
                    <Users className="w-4 h-4" />
                    <span>{pkg.groupSize}</span>
                  </div>
                </div>

                <div className="flex items-center justify-between">
                  <div className="flex items-center space-x-1">
                    <Star className="w-4 h-4 fill-yellow-400 text-yellow-400" />
                    <span className="font-semibold">{pkg.rating}</span>
                    <span className="text-sm text-gray-600">({pkg.reviews} reviews)</span>
                  </div>
                  <button className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors text-sm font-medium">
                    View Details
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

// Made with Bob
