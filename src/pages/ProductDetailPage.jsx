import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import './ProductDetailPage.css';
import { fetchProductById } from '../services/api';
import Loading from '../components/Loading/Loading';
import Error from '../components/Error/Error';

function ProductDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [product, setProduct] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    loadProduct();
  }, [id]);

  const loadProduct = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchProductById(id);
      setProduct(data);
    } catch (err) {
      setError(err.message || 'Failed to load product details');
    } finally {
      setLoading(false);
    }
  };

  const handleRetry = () => {
    loadProduct();
  };

  const handleBack = () => {
    navigate('/');
  };

  if (loading) {
    return <Loading />;
  }

  if (error) {
    return <Error message={error} onRetry={handleRetry} />;
  }

  if (!product) {
    return <Error message="Product not found" onRetry={handleRetry} />;
  }

  return (
    <div className="product-detail">
      <button className="product-detail__back" onClick={handleBack}>
        ← Back to Products
      </button>

      <div className="product-detail__container">
        <div className="product-detail__image-section">
          {product.image ? (
            <img
              src={product.image}
              alt={product.name}
              className="product-detail__image"
            />
          ) : (
            <div className="product-detail__image-placeholder">
              🌾
            </div>
          )}
        </div>

        <div className="product-detail__content">
          <div className="product-detail__header">
            <h1 className="product-detail__title">{product.name}</h1>
            {product.category && (
              <span className="product-detail__category">
                {product.category}
              </span>
            )}
          </div>

          <div className="product-detail__price-section">
            <span className="product-detail__price">
              ${product.price.toFixed(2)}
            </span>
            {product.originalPrice && product.originalPrice > product.price && (
              <span className="product-detail__original-price">
                ${product.originalPrice.toFixed(2)}
              </span>
            )}
          </div>

          <div className="product-detail__description">
            <h2 className="product-detail__section-title">Description</h2>
            <p className="product-detail__text">
              {product.description || product.summary}
            </p>
          </div>

          {product.details && (
            <div className="product-detail__specs">
              <h2 className="product-detail__section-title">Product Details</h2>
              <div className="product-detail__specs-list">
                {typeof product.details === 'object' ? (
                  Object.entries(product.details).map(([key, value]) => (
                    <div key={key} className="product-detail__spec-item">
                      <span className="product-detail__spec-label">
                        {key}:
                      </span>
                      <span className="product-detail__spec-value">
                        {value}
                      </span>
                    </div>
                  ))
                ) : (
                  <p className="product-detail__text">{product.details}</p>
                )}
              </div>
            </div>
          )}

          {product.inStock !== undefined && (
            <div className={`product-detail__stock ${product.inStock ? 'product-detail__stock--available' : 'product-detail__stock--unavailable'}`}>
              {product.inStock ? '✓ In Stock' : '✗ Out of Stock'}
            </div>
          )}

          <button className="product-detail__add-to-cart">
            Add to Cart
          </button>
        </div>
      </div>
    </div>
  );
}

export default ProductDetailPage;
