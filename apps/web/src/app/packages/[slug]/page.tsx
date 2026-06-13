'use client';

import { useState, useEffect } from 'react';
import { useParams, useRouter } from 'next/navigation';
import { api } from '@/lib/api';
import { useAuth } from '@/contexts/auth-context';

interface Package {
  id: string;
  title: string;
  slug: string;
  description: string;
  duration_days: number;
  duration_nights: number;
  max_group_size: number;
  min_group_size: number;
  difficulty_level: string;
  package_type: string;
  inclusions: string[];
  exclusions: string[];
  terms_and_conditions: string;
  cancellation_policy: string;
  base_price: number;
  discount_percentage: number;
  final_price: number;
  currency: string;
  cover_image_url: string;
  rating: number;
  review_count: number;
  booking_count: number;
}

interface Itinerary {
  id: string;
  day_number: number;
  title: string;
  description: string;
  activities: string[];
  meals_included: string[];
  accommodation_type: string;
}

export default function PackageDetailPage() {
  const params = useParams();
  const router = useRouter();
  const { user } = useAuth();
  const slug = params.slug as string;

  const [pkg, setPkg] = useState<Package | null>(null);
  const [itineraries, setItineraries] = useState<Itinerary[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState('overview');
  const [showBookingModal, setShowBookingModal] = useState(false);

  useEffect(() => {
    if (slug) {
      fetchPackage();
    }
  }, [slug]);

  const fetchPackage = async () => {
    try {
      setLoading(true);
      const response = await api.get(`/packages/${slug}`);
      setPkg(response.data.package);
      setItineraries(response.data.itineraries || []);
    } catch (error) {
      console.error('Error fetching package:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleBookNow = () => {
    if (!user) {
      router.push('/login?redirect=/packages/' + slug);
      return;
    }
    setShowBookingModal(true);
  };

  if (loading || !pkg) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Hero Section */}
      <div className="relative h-96">
        {pkg.cover_image_url ? (
          <img src={pkg.cover_image_url} alt={pkg.title} className="w-full h-full object-cover" />
        ) : (
          <div className="w-full h-full bg-gradient-to-br from-green-500 to-blue-600" />
        )}
        <div className="absolute inset-0 bg-black bg-opacity-40 flex items-end">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-8 w-full">
            <div className="flex items-center space-x-2 mb-2">
              <span className="bg-blue-600 text-white px-3 py-1 rounded-full text-sm font-semibold">
                {pkg.package_type}
              </span>
              <span className="bg-green-600 text-white px-3 py-1 rounded-full text-sm font-semibold">
                {pkg.difficulty_level}
              </span>
            </div>
            <h1 className="text-4xl md:text-5xl font-bold text-white mb-2">{pkg.title}</h1>
            <p className="text-xl text-white">
              {pkg.duration_days} Days / {pkg.duration_nights} Nights
            </p>
            <div className="flex items-center space-x-4 mt-4">
              <div className="flex items-center space-x-1 bg-white bg-opacity-20 backdrop-blur-sm px-3 py-1 rounded-full">
                <svg className="w-5 h-5 text-yellow-400" fill="currentColor" viewBox="0 0 20 20">
                  <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
                </svg>
                <span className="text-white font-semibold">{pkg.rating.toFixed(1)}</span>
                <span className="text-white text-sm">({pkg.review_count} reviews)</span>
              </div>
              <div className="bg-white bg-opacity-20 backdrop-blur-sm px-3 py-1 rounded-full">
                <span className="text-white text-sm">{pkg.booking_count} bookings</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="bg-white border-b sticky top-0 z-10">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex space-x-8">
            {['overview', 'itinerary', 'inclusions', 'policies'].map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`py-4 px-2 border-b-2 font-medium text-sm capitalize ${
                  activeTab === tab
                    ? 'border-blue-600 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Content */}
          <div className="lg:col-span-2">
            {activeTab === 'overview' && (
              <div className="bg-white rounded-lg shadow p-6">
                <h2 className="text-2xl font-bold text-gray-900 mb-4">About This Package</h2>
                <p className="text-gray-700 leading-relaxed whitespace-pre-line">{pkg.description}</p>
                
                <div className="mt-6 grid grid-cols-2 gap-4">
                  <div className="border rounded-lg p-4">
                    <div className="text-sm text-gray-500 mb-1">Group Size</div>
                    <div className="text-lg font-semibold text-gray-900">
                      {pkg.min_group_size} - {pkg.max_group_size} people
                    </div>
                  </div>
                  <div className="border rounded-lg p-4">
                    <div className="text-sm text-gray-500 mb-1">Difficulty</div>
                    <div className="text-lg font-semibold text-gray-900 capitalize">{pkg.difficulty_level}</div>
                  </div>
                </div>
              </div>
            )}

            {activeTab === 'itinerary' && (
              <div className="space-y-4">
                <h2 className="text-2xl font-bold text-gray-900 mb-4">Day-by-Day Itinerary</h2>
                {itineraries.length === 0 ? (
                  <div className="bg-white rounded-lg shadow p-6 text-center text-gray-500">
                    No itinerary available
                  </div>
                ) : (
                  itineraries.map((day) => (
                    <div key={day.id} className="bg-white rounded-lg shadow p-6">
                      <div className="flex items-start space-x-4">
                        <div className="flex-shrink-0 w-12 h-12 bg-blue-600 rounded-full flex items-center justify-center">
                          <span className="text-white font-bold">{day.day_number}</span>
                        </div>
                        <div className="flex-1">
                          <h3 className="text-xl font-bold text-gray-900 mb-2">{day.title}</h3>
                          <p className="text-gray-700 mb-4">{day.description}</p>
                          
                          {day.activities && day.activities.length > 0 && (
                            <div className="mb-3">
                              <h4 className="font-semibold text-gray-900 mb-2">Activities:</h4>
                              <ul className="list-disc list-inside space-y-1">
                                {day.activities.map((activity, idx) => (
                                  <li key={idx} className="text-gray-700">{activity}</li>
                                ))}
                              </ul>
                            </div>
                          )}
                          
                          <div className="flex items-center space-x-4 text-sm text-gray-600">
                            {day.meals_included && day.meals_included.length > 0 && (
                              <div className="flex items-center space-x-1">
                                <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                                  <path d="M3 1a1 1 0 000 2h1.22l.305 1.222a.997.997 0 00.01.042l1.358 5.43-.893.892C3.74 11.846 4.632 14 6.414 14H15a1 1 0 000-2H6.414l1-1H14a1 1 0 00.894-.553l3-6A1 1 0 0017 3H6.28l-.31-1.243A1 1 0 005 1H3zM16 16.5a1.5 1.5 0 11-3 0 1.5 1.5 0 013 0zM6.5 18a1.5 1.5 0 100-3 1.5 1.5 0 000 3z" />
                                </svg>
                                <span>Meals: {day.meals_included.join(', ')}</span>
                              </div>
                            )}
                            {day.accommodation_type && (
                              <div className="flex items-center space-x-1">
                                <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                                  <path d="M10.707 2.293a1 1 0 00-1.414 0l-7 7a1 1 0 001.414 1.414L4 10.414V17a1 1 0 001 1h2a1 1 0 001-1v-2a1 1 0 011-1h2a1 1 0 011 1v2a1 1 0 001 1h2a1 1 0 001-1v-6.586l.293.293a1 1 0 001.414-1.414l-7-7z" />
                                </svg>
                                <span>{day.accommodation_type}</span>
                              </div>
                            )}
                          </div>
                        </div>
                      </div>
                    </div>
                  ))
                )}
              </div>
            )}

            {activeTab === 'inclusions' && (
              <div className="space-y-6">
                <div className="bg-white rounded-lg shadow p-6">
                  <h2 className="text-2xl font-bold text-gray-900 mb-4">What's Included</h2>
                  {pkg.inclusions && pkg.inclusions.length > 0 ? (
                    <ul className="space-y-2">
                      {pkg.inclusions.map((item, idx) => (
                        <li key={idx} className="flex items-start">
                          <svg className="w-5 h-5 text-green-600 mt-0.5 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                          </svg>
                          <span className="text-gray-700">{item}</span>
                        </li>
                      ))}
                    </ul>
                  ) : (
                    <p className="text-gray-500">No inclusions listed</p>
                  )}
                </div>

                <div className="bg-white rounded-lg shadow p-6">
                  <h2 className="text-2xl font-bold text-gray-900 mb-4">What's Not Included</h2>
                  {pkg.exclusions && pkg.exclusions.length > 0 ? (
                    <ul className="space-y-2">
                      {pkg.exclusions.map((item, idx) => (
                        <li key={idx} className="flex items-start">
                          <svg className="w-5 h-5 text-red-600 mt-0.5 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                          </svg>
                          <span className="text-gray-700">{item}</span>
                        </li>
                      ))}
                    </ul>
                  ) : (
                    <p className="text-gray-500">No exclusions listed</p>
                  )}
                </div>
              </div>
            )}

            {activeTab === 'policies' && (
              <div className="space-y-6">
                {pkg.terms_and_conditions && (
                  <div className="bg-white rounded-lg shadow p-6">
                    <h2 className="text-2xl font-bold text-gray-900 mb-4">Terms & Conditions</h2>
                    <p className="text-gray-700 whitespace-pre-line">{pkg.terms_and_conditions}</p>
                  </div>
                )}

                {pkg.cancellation_policy && (
                  <div className="bg-white rounded-lg shadow p-6">
                    <h2 className="text-2xl font-bold text-gray-900 mb-4">Cancellation Policy</h2>
                    <p className="text-gray-700 whitespace-pre-line">{pkg.cancellation_policy}</p>
                  </div>
                )}
              </div>
            )}
          </div>

          {/* Booking Card */}
          <div className="lg:col-span-1">
            <div className="bg-white rounded-lg shadow-lg p-6 sticky top-24">
              <div className="mb-6">
                <div className="flex items-baseline space-x-2 mb-2">
                  <span className="text-3xl font-bold text-blue-600">
                    ₹{pkg.final_price.toLocaleString()}
                  </span>
                  <span className="text-gray-500">per person</span>
                </div>
                {pkg.discount_percentage > 0 && (
                  <div className="flex items-center space-x-2">
                    <span className="text-gray-400 line-through">₹{pkg.base_price.toLocaleString()}</span>
                    <span className="bg-green-100 text-green-800 px-2 py-1 rounded text-sm font-semibold">
                      {pkg.discount_percentage}% OFF
                    </span>
                  </div>
                )}
              </div>

              <button
                onClick={handleBookNow}
                className="w-full bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 transition-colors duration-200 mb-4"
              >
                Book Now
              </button>

              <div className="space-y-3 text-sm text-gray-600">
                <div className="flex items-center space-x-2">
                  <svg className="w-5 h-5 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                  </svg>
                  <span>Instant confirmation</span>
                </div>
                <div className="flex items-center space-x-2">
                  <svg className="w-5 h-5 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                  </svg>
                  <span>Free cancellation up to 24 hours</span>
                </div>
                <div className="flex items-center space-x-2">
                  <svg className="w-5 h-5 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                  </svg>
                  <span>24/7 customer support</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Booking Modal */}
      {showBookingModal && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-lg max-w-2xl w-full max-h-[90vh] overflow-y-auto">
            <div className="p-6">
              <div className="flex items-center justify-between mb-6">
                <h2 className="text-2xl font-bold text-gray-900">Book This Package</h2>
                <button
                  onClick={() => setShowBookingModal(false)}
                  className="text-gray-400 hover:text-gray-600"
                >
                  <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              </div>
              <p className="text-gray-600 mb-4">
                You will be redirected to the booking page to complete your reservation.
              </p>
              <button
                onClick={() => router.push(`/bookings/new?package=${pkg.id}`)}
                className="w-full bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 transition-colors duration-200"
              >
                Continue to Booking
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// Made with Bob
