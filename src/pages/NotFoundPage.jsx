import React from 'react';
import { useNavigate } from 'react-router-dom';
import './NotFoundPage.css';

function NotFoundPage() {
  const navigate = useNavigate();

  return (
    <div className="not-found">
      <div className="not-found__content">
        <h1 className="not-found__code">404</h1>
        <h2 className="not-found__title">Page Not Found</h2>
        <p className="not-found__message">
          Sorry, the page you're looking for doesn't exist.
        </p>
        <button 
          className="not-found__button" 
          onClick={() => navigate('/')}
        >
          Go Back to Products
        </button>
      </div>
    </div>
  );
}

export default NotFoundPage;
