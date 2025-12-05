import React from 'react';
import './CategoryFilter.css';

function CategoryFilter({ categories, selectedCategory, onCategoryChange, loading }) {
  return (
    <div className="category-filter">
      <h2 className="category-filter__title">Filter by Category</h2>
      <div className="category-filter__buttons">
        <button
          className={`category-filter__button ${!selectedCategory ? 'category-filter__button--active' : ''}`}
          onClick={() => onCategoryChange(null)}
          disabled={loading}
        >
          All Products
        </button>
        {categories.map((category) => (
          <button
            key={category.id}
            className={`category-filter__button ${selectedCategory === category.id ? 'category-filter__button--active' : ''}`}
            onClick={() => onCategoryChange(category.id)}
            disabled={loading}
          >
            {category.name}
          </button>
        ))}
      </div>
    </div>
  );
}

export default CategoryFilter;
