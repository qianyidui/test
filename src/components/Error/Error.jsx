import React from 'react';
import './Error.css';

function Error({ message, onRetry }) {
  return (
    <div className="error">
      <div className="error__icon">⚠️</div>
      <h2 className="error__title">Something went wrong</h2>
      <p className="error__message">{message}</p>
      {onRetry && (
        <button className="error__button" onClick={onRetry}>
          Try Again
        </button>
      )}
    </div>
  );
}

export default Error;
