import React, { useState, useEffect } from 'react';
import { toast } from 'react-toastify';
import { itemsAPI, cartAPI, ordersAPI } from '../services/api';
import ItemCard from '../components/ItemCard';

const Home = () => {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [cart, setCart] = useState(null);
  const [orders, setOrders] = useState([]);

  useEffect(() => {
    fetchItems();
    fetchUserCart();
    fetchUserOrders();
  }, []);

  const fetchItems = async () => {
    try {
      const response = await itemsAPI.getItems();
      setItems(response.data.items);
    } catch (error) {
      toast.error('Failed to fetch items');
    } finally {
      setLoading(false);
    }
  };

  const fetchUserCart = async () => {
    try {
      const response = await cartAPI.getUserCart();
      setCart(response.data.cart);
    } catch (error) {
      // Cart might not exist yet, which is fine
    }
  };

  const fetchUserOrders = async () => {
    try {
      const response = await ordersAPI.getUserOrders();
      setOrders(response.data.orders);
    } catch (error) {
      // Orders might not exist yet, which is fine
    }
  };

  const handleCheckout = async () => {
    if (!cart || cart.cart_items?.length === 0) {
      toast.error('Your cart is empty');
      return;
    }

    try {
      await ordersAPI.createOrder({ cart_id: cart.id });
      toast.success('Order successful!');
      setCart(null);
      fetchUserOrders();
    } catch (error) {
      const message = error.response?.data?.error || 'Failed to create order';
      toast.error(message);
    }
  };

  const handleViewCart = () => {
    if (!cart || cart.cart_items?.length === 0) {
      toast.info('Your cart is empty');
      return;
    }

    const cartItems = cart.cart_items.map(item => 
      `${item.item.name} (Qty: ${item.quantity})`
    ).join('\n');
    
    window.alert(`Cart Items:\n${cartItems}`);
  };

  const handleViewOrders = () => {
    if (orders.length === 0) {
      toast.info('No orders found');
      return;
    }

    const orderIds = orders.map(order => `Order #${order.id}`).join('\n');
    window.alert(`Order History:\n${orderIds}`);
  };

  if (loading) {
    return (
      <div className="container">
        <div style={{ textAlign: 'center', marginTop: '50px' }}>
          <div style={{ fontSize: '24px', color: 'white' }}>Loading...</div>
        </div>
      </div>
    );
  }

  return (
    <div className="container">
      {/* Header Actions */}
      <div style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        alignItems: 'center',
        marginBottom: '32px',
        flexWrap: 'wrap',
        gap: '16px'
      }}>
        <h1 style={{ color: 'white', margin: 0 }}>🛍️ Shopping Portal</h1>
        
        <div style={{ display: 'flex', gap: '12px', flexWrap: 'wrap' }}>
          <button onClick={handleViewCart} className="btn btn-secondary">
            🛒 Cart
          </button>
          <button onClick={handleViewOrders} className="btn btn-secondary">
            📋 Order History
          </button>
          <button onClick={handleCheckout} className="btn btn-primary">
            💳 Checkout
          </button>
        </div>
      </div>

      {/* Items Grid */}
      <div className="grid grid-3">
        {items.map((item) => (
          <ItemCard key={item.id} item={item} />
        ))}
      </div>

      {items.length === 0 && (
        <div style={{ textAlign: 'center', color: 'white', marginTop: '50px' }}>
          <h3>No items available</h3>
          <p>Check back later for new products!</p>
        </div>
      )}
    </div>
  );
};

export default Home; 