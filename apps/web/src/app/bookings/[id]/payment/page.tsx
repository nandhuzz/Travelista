'use client';

import { useState, useEffect } from 'react';
import { useParams, useRouter } from 'next/navigation';
import { api } from '@/lib/api';
import { useAuth } from '@/contexts/auth-context';

interface Booking {
  id: string;
  booking_number: string;
  final_amount: number;
  currency: string;
  payment_status: string;
  booking_status: string;
}

declare global {
  interface Window {
    Razorpay: any;
  }
}

export default function PaymentPage() {
  const params = useParams();
  const router = useRouter();
  const { user } = useAuth();
  const bookingId = params.id as string;

  const [booking, setBooking] = useState<Booking | null>(null);
  const [loading, setLoading] = useState(false);
  const [paymentMethod, setPaymentMethod] = useState('razorpay');

  useEffect(() => {
    if (!user) {
      router.push('/login');
      return;
    }
    if (bookingId) {
      fetchBooking();
    }

    // Load Razorpay script
    const script = document.createElement('script');
    script.src = 'https://checkout.razorpay.com/v1/checkout.js';
    script.async = true;
    document.body.appendChild(script);

    return () => {
      document.body.removeChild(script);
    };
  }, [bookingId, user]);

  const fetchBooking = async () => {
    try {
      const response = await api.get(`/bookings/${bookingId}`);
      setBooking(response.data.booking);
      
      // If already paid, redirect to success page
      if (response.data.booking.payment_status === 'completed') {
        router.push(`/bookings/${bookingId}/success`);
      }
    } catch (error) {
      console.error('Error fetching booking:', error);
    }
  };

  const initiatePayment = async () => {
    try {
      setLoading(true);

      // Initiate payment
      const response = await api.post('/payments/initiate', {
        booking_id: bookingId,
        payment_method: paymentMethod === 'razorpay' ? 'upi' : 'credit_card',
        payment_gateway: paymentMethod,
        amount: booking!.final_amount,
        currency: booking!.currency || 'INR',
        payment_type: 'full',
      });

      const paymentData = response.data;

      if (paymentMethod === 'razorpay') {
        handleRazorpayPayment(paymentData);
      } else {
        // Handle other payment gateways
        alert('Payment gateway not implemented yet');
      }
    } catch (error: any) {
      console.error('Error initiating payment:', error);
      alert(error.response?.data?.error || 'Failed to initiate payment');
      setLoading(false);
    }
  };

  const handleRazorpayPayment = (paymentData: any) => {
    const options = {
      key: paymentData.gateway_key,
      amount: paymentData.amount * 100, // Razorpay expects amount in paise
      currency: paymentData.currency,
      name: 'Travelista',
      description: `Booking #${booking?.booking_number}`,
      order_id: paymentData.gateway_data.order_id,
      handler: async function (response: any) {
        await verifyPayment(
          paymentData.payment_id,
          response.razorpay_payment_id,
          response.razorpay_signature
        );
      },
      prefill: {
        name: user?.first_name + ' ' + user?.last_name,
        email: user?.email,
        contact: user?.phone || '',
      },
      theme: {
        color: '#2563eb',
      },
      modal: {
        ondismiss: function () {
          setLoading(false);
        },
      },
    };

    const razorpay = new window.Razorpay(options);
    razorpay.open();
  };

  const verifyPayment = async (
    paymentId: string,
    gatewayTransactionId: string,
    signature: string
  ) => {
    try {
      const response = await api.post('/payments/verify', {
        payment_id: paymentId,
        gateway_transaction_id: gatewayTransactionId,
        gateway_signature: signature,
        gateway_response: JSON.stringify({
          razorpay_payment_id: gatewayTransactionId,
          razorpay_signature: signature,
        }),
      });

      if (response.data.success) {
        router.push(`/bookings/${bookingId}/success`);
      } else {
        alert('Payment verification failed: ' + response.data.failure_reason);
        setLoading(false);
      }
    } catch (error: any) {
      console.error('Error verifying payment:', error);
      alert(error.response?.data?.error || 'Payment verification failed');
      setLoading(false);
    }
  };

  if (!booking) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900 mb-2">Complete Payment</h1>
          <p className="text-gray-600">Booking #{booking.booking_number}</p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Payment Methods */}
          <div className="lg:col-span-2">
            <div className="bg-white rounded-lg shadow p-6 mb-6">
              <h2 className="text-xl font-bold text-gray-900 mb-6">Select Payment Method</h2>

              <div className="space-y-4">
                {/* Razorpay */}
                <label className="flex items-center p-4 border-2 rounded-lg cursor-pointer hover:border-blue-500 transition-colors">
                  <input
                    type="radio"
                    name="payment_method"
                    value="razorpay"
                    checked={paymentMethod === 'razorpay'}
                    onChange={(e) => setPaymentMethod(e.target.value)}
                    className="w-4 h-4 text-blue-600"
                  />
                  <div className="ml-4 flex-1">
                    <div className="flex items-center justify-between">
                      <div>
                        <div className="font-semibold text-gray-900">Razorpay</div>
                        <div className="text-sm text-gray-600">
                          UPI, Cards, Net Banking, Wallets
                        </div>
                      </div>
                      <img
                        src="https://razorpay.com/assets/razorpay-glyph.svg"
                        alt="Razorpay"
                        className="h-8"
                      />
                    </div>
                  </div>
                </label>

                {/* Stripe (Placeholder) */}
                <label className="flex items-center p-4 border-2 rounded-lg cursor-pointer hover:border-blue-500 transition-colors opacity-50">
                  <input
                    type="radio"
                    name="payment_method"
                    value="stripe"
                    disabled
                    className="w-4 h-4 text-blue-600"
                  />
                  <div className="ml-4 flex-1">
                    <div className="flex items-center justify-between">
                      <div>
                        <div className="font-semibold text-gray-900">Stripe</div>
                        <div className="text-sm text-gray-600">
                          International Cards (Coming Soon)
                        </div>
                      </div>
                    </div>
                  </div>
                </label>
              </div>
            </div>

            {/* Security Info */}
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
              <div className="flex items-start space-x-3">
                <svg
                  className="w-6 h-6 text-blue-600 flex-shrink-0 mt-0.5"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    fillRule="evenodd"
                    d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z"
                    clipRule="evenodd"
                  />
                </svg>
                <div>
                  <h3 className="font-semibold text-blue-900 mb-1">Secure Payment</h3>
                  <p className="text-sm text-blue-800">
                    Your payment information is encrypted and secure. We never store your card
                    details.
                  </p>
                </div>
              </div>
            </div>
          </div>

          {/* Payment Summary */}
          <div className="lg:col-span-1">
            <div className="bg-white rounded-lg shadow-lg p-6 sticky top-24">
              <h3 className="text-lg font-bold text-gray-900 mb-4">Payment Summary</h3>

              <div className="space-y-3 mb-6">
                <div className="flex justify-between text-gray-700">
                  <span>Booking Amount</span>
                  <span>₹{(booking.final_amount / 1.18).toFixed(2)}</span>
                </div>
                <div className="flex justify-between text-gray-700">
                  <span>Taxes & Fees</span>
                  <span>₹{(booking.final_amount - booking.final_amount / 1.18).toFixed(2)}</span>
                </div>
              </div>

              <div className="border-t pt-4 mb-6">
                <div className="flex justify-between items-center">
                  <span className="text-lg font-bold text-gray-900">Total Amount</span>
                  <span className="text-2xl font-bold text-blue-600">
                    ₹{booking.final_amount.toLocaleString()}
                  </span>
                </div>
              </div>

              <button
                onClick={initiatePayment}
                disabled={loading}
                className="w-full bg-blue-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-blue-700 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors duration-200"
              >
                {loading ? (
                  <span className="flex items-center justify-center">
                    <svg
                      className="animate-spin -ml-1 mr-3 h-5 w-5 text-white"
                      xmlns="http://www.w3.org/2000/svg"
                      fill="none"
                      viewBox="0 0 24 24"
                    >
                      <circle
                        className="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        strokeWidth="4"
                      ></circle>
                      <path
                        className="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                      ></path>
                    </svg>
                    Processing...
                  </span>
                ) : (
                  'Pay Now'
                )}
              </button>

              <p className="text-xs text-gray-500 text-center mt-4">
                By proceeding, you agree to our Terms & Conditions
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

// Made with Bob
