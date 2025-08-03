import React, { useState } from 'react';
import { toast } from 'react-toastify';
import { cartAPI } from '../services/api';

const ItemCard = ({ item }) => {
  const [loading, setLoading] = useState(false);

  const handleAddToCart = async () => {
    setLoading(true);
    try {
      await cartAPI.addToCart({
        item_id: item.id,
        quantity: 1,
      });
      toast.success(`${item.name} added to cart!`);
    } catch (error) {
      const message = error.response?.data?.error || 'Failed to add item to cart';
      toast.error(message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="card">
      <div style={{ textAlign: 'center', marginBottom: '16px' }}>
        <div style={{
          width: '80px',
          height: '80px',
          background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
          borderRadius: '50%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          margin: '0 auto 16px',
          fontSize: '32px',
          color: 'white'
        }}>
          🛍️
        </div>
      </div>
      
      <h3 style={{ marginBottom: '8px', color: '#333' }}>
        {item.name}
      </h3>
      
      <p style={{ 
        color: '#6c757d', 
        marginBottom: '16px',
        fontSize: '14px',
        lineHeight: '1.4'
      }}>
        {item.description}
      </p>
      
      <div style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        alignItems: 'center',
        marginBottom: '16px'
      }}>
        <span style={{ 
          fontSize: '24px', 
          fontWeight: 'bold', 
          color: '#667eea' 
        }}>
          ${item.price.toFixed(2)}
        </span>
      </div>
      
      <button
        onClick={handleAddToCart}
        disabled={loading}
        className="btn btn-primary"
        style={{ width: '100%' }}
      >
        {loading ? 'Adding...' : 'Add to Cart'}
      </button>
    </div>
  );
};

export default ItemCard; 