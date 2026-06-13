'use client';

import { useState, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { api } from '@/lib/api';
import { useAuth } from '@/contexts/auth-context';

interface Package {
  id: string;
  title: string;
  duration_days: number;
  duration_nights: number;
  final_price: number;
  currency: string;
}

interface Traveler {
  first_name: string;
  last_name: string;
  date_of_birth: string;
  gender: string;
  id_type: string;
  id_number: string;
  nationality: string;
  passport_number: string;
  passport_expiry: string;
  emergency_contact: string;
  special_requirements: string;
}

export default function NewBookingPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user } = useAuth();
  const packageId = searchParams.get('package');

  const [pkg, setPkg] = useState<Package | null>(null);
  const [loading, setLoading] = useState(false);
  const [step, setStep] = useState(1);
  
  const [bookingData, setBookingData] = useState({
    travel_start_date: '',
    travel_end_date: '',
    number_of_travelers: 1,
    special_requests: '',
  });

  const [travelers, setTravelers] = useState<Traveler[]>([
    {
      first_name: '',
      last_name: '',
      date_of_birth: '',
      gender: '',
      id_type: '',
      id_number: '',
      nationality: '',
      passport_number: '',
      passport_expiry: '',
      emergency_contact: '',
      special_requirements: '',
    },
  ]);

  useEffect(() => {
    if (!user) {
      router.push('/login');
      return;
    }
    if (packageId) {
      fetchPackage();
    }
  }, [packageId, user]);

  const fetchPackage = async () => {
    try {
      const response = await api.get(`/packages/${packageId}`);
      setPkg(response.data.package);
    } catch (error) {
      console.error('Error fetching package:', error);
    }
  };

  const handleTravelerCountChange = (count: number) => {
    setBookingData({ ...bookingData, number_of_travelers: count });
    
    const newTravelers = [...travelers];
    if (count > travelers.length) {
      for (let i = travelers.length; i < count; i++) {
        newTravelers.push({
          first_name: '',
          last_name: '',
          date_of_birth: '',
          gender: '',
          id_type: '',
          id_number: '',
          nationality: '',
          passport_number: '',
          passport_expiry: '',
          emergency_contact: '',
          special_requirements: '',
        });
      }
    } else {
      newTravelers.splice(count);
    }
    setTravelers(newTravelers);
  };

  const updateTraveler = (index: number, field: string, value: string) => {
    const newTravelers = [...travelers];
    newTravelers[index] = { ...newTravelers[index], [field]: value };
    setTravelers(newTravelers);
  };

  const handleSubmit = async () => {
    try {
      setLoading(true);

      const bookingPayload = {
        package_id: packageId,
        travel_start_date: bookingData.travel_start_date,
        travel_end_date: bookingData.travel_end_date,
        number_of_travelers: bookingData.number_of_travelers,
        special_requests: bookingData.special_requests,
        travelers: travelers,
      };

      const response = await api.post('/bookings', bookingPayload);
      const bookingId = response.data.booking.id;

      // Redirect to payment page
      router.push(`/bookings/${bookingId}/payment`);
    } catch (error: any) {
      console.error('Error creating booking:', error);
      alert(error.response?.data?.error || 'Failed to create booking');
    } finally {
      setLoading(false);
    }
  };

  if (!pkg) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  const totalAmount = pkg.final_price * bookingData.number_of_travelers;
  const taxAmount = totalAmount * 0.18;
  const finalAmount = totalAmount + taxAmount;

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900 mb-2">Complete Your Booking</h1>
          <p className="text-gray-600">{pkg.title}</p>
        </div>

        {/* Progress Steps */}
        <div className="mb-8">
          <div className="flex items-center justify-center space-x-4">
            {[1, 2, 3].map((s) => (
              <div key={s} className="flex items-center">
                <div
                  className={`w-10 h-10 rounded-full flex items-center justify-center font-semibold ${
                    step >= s ? 'bg-blue-600 text-white' : 'bg-gray-300 text-gray-600'
                  }`}
                >
                  {s}
                </div>
                {s < 3 && (
                  <div
                    className={`w-24 h-1 ${step > s ? 'bg-blue-600' : 'bg-gray-300'}`}
                  />
                )}
              </div>
            ))}
          </div>
          <div className="flex justify-center space-x-32 mt-2">
            <span className="text-sm text-gray-600">Travel Dates</span>
            <span className="text-sm text-gray-600">Travelers</span>
            <span className="text-sm text-gray-600">Review</span>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Form */}
          <div className="lg:col-span-2">
            {step === 1 && (
              <div className="bg-white rounded-lg shadow p-6">
                <h2 className="text-xl font-bold text-gray-900 mb-6">Select Travel Dates</h2>
                
                <div className="space-y-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Start Date
                    </label>
                    <input
                      type="date"
                      className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                      value={bookingData.travel_start_date}
                      onChange={(e) => setBookingData({ ...bookingData, travel_start_date: e.target.value })}
                      min={new Date().toISOString().split('T')[0]}
                      required
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      End Date
                    </label>
                    <input
                      type="date"
                      className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                      value={bookingData.travel_end_date}
                      onChange={(e) => setBookingData({ ...bookingData, travel_end_date: e.target.value })}
                      min={bookingData.travel_start_date || new Date().toISOString().split('T')[0]}
                      required
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Number of Travelers
                    </label>
                    <input
                      type="number"
                      min="1"
                      max="20"
                      className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                      value={bookingData.number_of_travelers}
                      onChange={(e) => handleTravelerCountChange(parseInt(e.target.value))}
                      required
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Special Requests (Optional)
                    </label>
                    <textarea
                      rows={4}
                      className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                      value={bookingData.special_requests}
                      onChange={(e) => setBookingData({ ...bookingData, special_requests: e.target.value })}
                      placeholder="Any special requirements or requests..."
                    />
                  </div>
                </div>

                <button
                  onClick={() => setStep(2)}
                  disabled={!bookingData.travel_start_date || !bookingData.travel_end_date}
                  className="mt-6 w-full bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors duration-200"
                >
                  Continue to Traveler Details
                </button>
              </div>
            )}

            {step === 2 && (
              <div className="space-y-6">
                <h2 className="text-xl font-bold text-gray-900">Traveler Information</h2>
                
                {travelers.map((traveler, index) => (
                  <div key={index} className="bg-white rounded-lg shadow p-6">
                    <h3 className="text-lg font-semibold text-gray-900 mb-4">
                      Traveler {index + 1}
                    </h3>
                    
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          First Name *
                        </label>
                        <input
                          type="text"
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.first_name}
                          onChange={(e) => updateTraveler(index, 'first_name', e.target.value)}
                          required
                        />
                      </div>

                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Last Name *
                        </label>
                        <input
                          type="text"
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.last_name}
                          onChange={(e) => updateTraveler(index, 'last_name', e.target.value)}
                          required
                        />
                      </div>

                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Date of Birth
                        </label>
                        <input
                          type="date"
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.date_of_birth}
                          onChange={(e) => updateTraveler(index, 'date_of_birth', e.target.value)}
                        />
                      </div>

                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Gender
                        </label>
                        <select
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.gender}
                          onChange={(e) => updateTraveler(index, 'gender', e.target.value)}
                        >
                          <option value="">Select</option>
                          <option value="male">Male</option>
                          <option value="female">Female</option>
                          <option value="other">Other</option>
                        </select>
                      </div>

                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Nationality
                        </label>
                        <input
                          type="text"
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.nationality}
                          onChange={(e) => updateTraveler(index, 'nationality', e.target.value)}
                        />
                      </div>

                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          ID Type
                        </label>
                        <select
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.id_type}
                          onChange={(e) => updateTraveler(index, 'id_type', e.target.value)}
                        >
                          <option value="">Select</option>
                          <option value="passport">Passport</option>
                          <option value="aadhar">Aadhar Card</option>
                          <option value="driving_license">Driving License</option>
                        </select>
                      </div>

                      <div className="md:col-span-2">
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          ID Number
                        </label>
                        <input
                          type="text"
                          className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                          value={traveler.id_number}
                          onChange={(e) => updateTraveler(index, 'id_number', e.target.value)}
                        />
                      </div>
                    </div>
                  </div>
                ))}

                <div className="flex space-x-4">
                  <button
                    onClick={() => setStep(1)}
                    className="flex-1 bg-gray-200 text-gray-700 py-3 px-6 rounded-lg font-semibold hover:bg-gray-300 transition-colors duration-200"
                  >
                    Back
                  </button>
                  <button
                    onClick={() => setStep(3)}
                    disabled={travelers.some(t => !t.first_name || !t.last_name)}
                    className="flex-1 bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    Review Booking
                  </button>
                </div>
              </div>
            )}

            {step === 3 && (
              <div className="bg-white rounded-lg shadow p-6">
                <h2 className="text-xl font-bold text-gray-900 mb-6">Review Your Booking</h2>
                
                <div className="space-y-6">
                  <div>
                    <h3 className="font-semibold text-gray-900 mb-2">Travel Dates</h3>
                    <p className="text-gray-700">
                      {new Date(bookingData.travel_start_date).toLocaleDateString()} - {new Date(bookingData.travel_end_date).toLocaleDateString()}
                    </p>
                  </div>

                  <div>
                    <h3 className="font-semibold text-gray-900 mb-2">Travelers ({bookingData.number_of_travelers})</h3>
                    <ul className="space-y-2">
                      {travelers.map((traveler, index) => (
                        <li key={index} className="text-gray-700">
                          {index + 1}. {traveler.first_name} {traveler.last_name}
                        </li>
                      ))}
                    </ul>
                  </div>

                  {bookingData.special_requests && (
                    <div>
                      <h3 className="font-semibold text-gray-900 mb-2">Special Requests</h3>
                      <p className="text-gray-700">{bookingData.special_requests}</p>
                    </div>
                  )}
                </div>

                <div className="flex space-x-4 mt-8">
                  <button
                    onClick={() => setStep(2)}
                    className="flex-1 bg-gray-200 text-gray-700 py-3 px-6 rounded-lg font-semibold hover:bg-gray-300 transition-colors duration-200"
                  >
                    Back
                  </button>
                  <button
                    onClick={handleSubmit}
                    disabled={loading}
                    className="flex-1 bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    {loading ? 'Processing...' : 'Proceed to Payment'}
                  </button>
                </div>
              </div>
            )}
          </div>

          {/* Price Summary */}
          <div className="lg:col-span-1">
            <div className="bg-white rounded-lg shadow-lg p-6 sticky top-24">
              <h3 className="text-lg font-bold text-gray-900 mb-4">Price Summary</h3>
              
              <div className="space-y-3 mb-4">
                <div className="flex justify-between text-gray-700">
                  <span>₹{pkg.final_price.toLocaleString()} × {bookingData.number_of_travelers} travelers</span>
                  <span>₹{totalAmount.toLocaleString()}</span>
                </div>
                <div className="flex justify-between text-gray-700">
                  <span>Taxes & Fees (18%)</span>
                  <span>₹{taxAmount.toLocaleString()}</span>
                </div>
              </div>

              <div className="border-t pt-4">
                <div className="flex justify-between items-center">
                  <span className="text-lg font-bold text-gray-900">Total</span>
                  <span className="text-2xl font-bold text-blue-600">
                    ₹{finalAmount.toLocaleString()}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

// Made with Bob
