'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { api } from '@/lib/api';
import { useAuth } from '@/contexts/auth-context';

interface Booking {
  id: string;
  booking_number: string;
  user_id: string;
  package_id: string;
  travel_start_date: string;
  travel_end_date: string;
  number_of_travelers: number;
  final_amount: number;
  currency: string;
  payment_status: string;
  booking_status: string;
  created_at: string;
  package_title?: string;
  cover_image?: string;
}

interface Package {
  id: string;
  title: string;
  slug: string;
  final_price: number;
  booking_count: number;
  view_count: number;
  rating: number;
  is_active: boolean;
}

export default function AgentDashboardPage() {
  const router = useRouter();
  const { user } = useAuth();

  const [bookings, setBookings] = useState<Booking[]>([]);
  const [packages, setPackages] = useState<Package[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState('bookings');
  const [statusFilter, setStatusFilter] = useState('all');

  useEffect(() => {
    if (!user || user.role !== 'agent') {
      router.push('/dashboard');
      return;
    }
    fetchData();
  }, [user, statusFilter]);

  const fetchData = async () => {
    try {
      setLoading(true);
      
      // Fetch bookings
      const params = statusFilter !== 'all' ? `?status=${statusFilter}` : '';
      const bookingsResponse = await api.get(`/bookings${params}`);
      setBookings(bookingsResponse.data.bookings || []);

      // Fetch packages
      const packagesResponse = await api.get('/packages');
      setPackages(packagesResponse.data.packages || []);
    } catch (error) {
      console.error('Error fetching data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleStatusUpdate = async (bookingId: string, newStatus: string) => {
    try {
      await api.put(`/bookings/${bookingId}/status`, {
        booking_status: newStatus,
      });
      fetchData();
      alert('Booking status updated successfully');
    } catch (error: any) {
      console.error('Error updating booking:', error);
      alert(error.response?.data?.error || 'Failed to update booking status');
    }
  };

  const stats = {
    totalBookings: bookings.length,
    pendingBookings: bookings.filter(b => b.booking_status === 'pending').length,
    confirmedBookings: bookings.filter(b => b.booking_status === 'confirmed').length,
    totalRevenue: bookings
      .filter(b => b.payment_status === 'completed')
      .reduce((sum, b) => sum + b.final_amount, 0),
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <h1 className="text-3xl font-bold text-gray-900">Agent Dashboard</h1>
          <p className="mt-2 text-gray-600">Manage your bookings and packages</p>
        </div>
      </div>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div className="bg-white rounded-lg shadow p-6">
            <div className="text-sm text-gray-600 mb-1">Total Bookings</div>
            <div className="text-3xl font-bold text-gray-900">{stats.totalBookings}</div>
          </div>
          <div className="bg-white rounded-lg shadow p-6">
            <div className="text-sm text-gray-600 mb-1">Pending</div>
            <div className="text-3xl font-bold text-yellow-600">{stats.pendingBookings}</div>
          </div>
          <div className="bg-white rounded-lg shadow p-6">
            <div className="text-sm text-gray-600 mb-1">Confirmed</div>
            <div className="text-3xl font-bold text-green-600">{stats.confirmedBookings}</div>
          </div>
          <div className="bg-white rounded-lg shadow p-6">
            <div className="text-sm text-gray-600 mb-1">Total Revenue</div>
            <div className="text-3xl font-bold text-blue-600">
              ₹{stats.totalRevenue.toLocaleString()}
            </div>
          </div>
        </div>

        {/* Tabs */}
        <div className="bg-white rounded-lg shadow mb-6">
          <div className="border-b">
            <div className="flex space-x-8 px-6">
              {['bookings', 'packages'].map((tab) => (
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

          {/* Bookings Tab */}
          {activeTab === 'bookings' && (
            <div className="p-6">
              {/* Filters */}
              <div className="mb-6 flex items-center space-x-4">
                <label className="text-sm font-medium text-gray-700">Filter by Status:</label>
                <select
                  className="px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <option value="all">All Bookings</option>
                  <option value="pending">Pending</option>
                  <option value="confirmed">Confirmed</option>
                  <option value="in_progress">In Progress</option>
                  <option value="completed">Completed</option>
                  <option value="cancelled">Cancelled</option>
                </select>
              </div>

              {/* Bookings List */}
              {loading ? (
                <div className="flex justify-center py-12">
                  <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
                </div>
              ) : bookings.length === 0 ? (
                <div className="text-center py-12">
                  <p className="text-gray-500 text-lg">No bookings found</p>
                </div>
              ) : (
                <div className="space-y-4">
                  {bookings.map((booking) => (
                    <div key={booking.id} className="border rounded-lg p-6 hover:shadow-md transition-shadow">
                      <div className="flex items-start justify-between">
                        <div className="flex-1">
                          <div className="flex items-center space-x-3 mb-2">
                            <h3 className="text-lg font-semibold text-gray-900">
                              {booking.package_title || 'Package'}
                            </h3>
                            <span className={`px-3 py-1 rounded-full text-xs font-semibold ${
                              booking.booking_status === 'confirmed' ? 'bg-green-100 text-green-800' :
                              booking.booking_status === 'pending' ? 'bg-yellow-100 text-yellow-800' :
                              booking.booking_status === 'cancelled' ? 'bg-red-100 text-red-800' :
                              'bg-blue-100 text-blue-800'
                            }`}>
                              {booking.booking_status}
                            </span>
                            <span className={`px-3 py-1 rounded-full text-xs font-semibold ${
                              booking.payment_status === 'completed' ? 'bg-green-100 text-green-800' :
                              booking.payment_status === 'pending' ? 'bg-yellow-100 text-yellow-800' :
                              'bg-gray-100 text-gray-800'
                            }`}>
                              Payment: {booking.payment_status}
                            </span>
                          </div>
                          
                          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm text-gray-600 mb-4">
                            <div>
                              <span className="font-medium">Booking #:</span> {booking.booking_number}
                            </div>
                            <div>
                              <span className="font-medium">Travelers:</span> {booking.number_of_travelers}
                            </div>
                            <div>
                              <span className="font-medium">Travel Date:</span> {new Date(booking.travel_start_date).toLocaleDateString()}
                            </div>
                            <div>
                              <span className="font-medium">Amount:</span> ₹{booking.final_amount.toLocaleString()}
                            </div>
                          </div>

                          <div className="flex items-center space-x-3">
                            <Link
                              href={`/bookings/${booking.id}`}
                              className="text-blue-600 hover:text-blue-700 font-medium text-sm"
                            >
                              View Details →
                            </Link>
                            
                            {booking.booking_status === 'pending' && (
                              <button
                                onClick={() => handleStatusUpdate(booking.id, 'confirmed')}
                                className="px-4 py-2 bg-green-600 text-white rounded-lg text-sm font-medium hover:bg-green-700"
                              >
                                Confirm Booking
                              </button>
                            )}
                            
                            {booking.booking_status === 'confirmed' && (
                              <button
                                onClick={() => handleStatusUpdate(booking.id, 'in_progress')}
                                className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700"
                              >
                                Mark In Progress
                              </button>
                            )}
                            
                            {booking.booking_status === 'in_progress' && (
                              <button
                                onClick={() => handleStatusUpdate(booking.id, 'completed')}
                                className="px-4 py-2 bg-purple-600 text-white rounded-lg text-sm font-medium hover:bg-purple-700"
                              >
                                Mark Completed
                              </button>
                            )}
                          </div>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {/* Packages Tab */}
          {activeTab === 'packages' && (
            <div className="p-6">
              <div className="flex justify-between items-center mb-6">
                <h2 className="text-xl font-bold text-gray-900">My Packages</h2>
                <Link
                  href="/agent/packages/new"
                  className="px-4 py-2 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700"
                >
                  + Create New Package
                </Link>
              </div>

              {loading ? (
                <div className="flex justify-center py-12">
                  <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
                </div>
              ) : packages.length === 0 ? (
                <div className="text-center py-12">
                  <p className="text-gray-500 text-lg mb-4">No packages created yet</p>
                  <Link
                    href="/agent/packages/new"
                    className="inline-block px-6 py-3 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700"
                  >
                    Create Your First Package
                  </Link>
                </div>
              ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                  {packages.map((pkg) => (
                    <div key={pkg.id} className="border rounded-lg overflow-hidden hover:shadow-lg transition-shadow">
                      <div className="p-6">
                        <div className="flex items-center justify-between mb-3">
                          <h3 className="text-lg font-semibold text-gray-900">{pkg.title}</h3>
                          <span className={`px-2 py-1 rounded text-xs font-semibold ${
                            pkg.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'
                          }`}>
                            {pkg.is_active ? 'Active' : 'Inactive'}
                          </span>
                        </div>
                        
                        <div className="space-y-2 text-sm text-gray-600 mb-4">
                          <div className="flex justify-between">
                            <span>Price:</span>
                            <span className="font-semibold text-gray-900">₹{pkg.final_price.toLocaleString()}</span>
                          </div>
                          <div className="flex justify-between">
                            <span>Bookings:</span>
                            <span className="font-semibold text-gray-900">{pkg.booking_count}</span>
                          </div>
                          <div className="flex justify-between">
                            <span>Views:</span>
                            <span className="font-semibold text-gray-900">{pkg.view_count}</span>
                          </div>
                          <div className="flex justify-between">
                            <span>Rating:</span>
                            <span className="font-semibold text-gray-900">{pkg.rating.toFixed(1)} ⭐</span>
                          </div>
                        </div>

                        <div className="flex space-x-2">
                          <Link
                            href={`/packages/${pkg.slug}`}
                            className="flex-1 text-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50"
                          >
                            View
                          </Link>
                          <Link
                            href={`/agent/packages/${pkg.id}/edit`}
                            className="flex-1 text-center px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700"
                          >
                            Edit
                          </Link>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// Made with Bob
