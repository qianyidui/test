import React from 'react';
import { Link } from 'react-router-dom';
import './ProductCard.css';

function ProductCard({ product }) {
  return (
    <div className="product-card">
      <Link to={`/products/${product.id}`} className="product-card__link">
        <div className="product-card__image-container">
          {product.image ? (
            <img 
              src={product.image} 
              alt={product.name} 
              className="product-card__image"
            />
          ) : (
            <div className="product-card__image-placeholder">
              🌾
            </div>
          )}
        </div>
        <div className="product-card__content">
          <h3 className="product-card__name">{product.name}</h3>
          <p className="product-card__summary">
            {product.summary || product.description}
          </p>
          <div className="product-card__footer">
            <span className="product-card__price">
              ${product.price.toFixed(2)}
            </span>
            {product.category && (
              <span className="product-card__category">
                {product.category}
              </span>
            )}
          </div>
        </div>
      </Link>
    </div>
  );
}

export default ProductCard;
