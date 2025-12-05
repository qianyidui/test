import React, { useState, useEffect } from 'react';
import './ProductsPage.css';
import { fetchCategories, fetchProducts } from '../services/api';
import CategoryFilter from '../components/CategoryFilter/CategoryFilter';
import ProductCard from '../components/ProductCard/ProductCard';
import Loading from '../components/Loading/Loading';
import Error from '../components/Error/Error';

function ProductsPage() {
  const [categories, setCategories] = useState([]);
  const [products, setProducts] = useState([]);
  const [selectedCategory, setSelectedCategory] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    loadData();
  }, []);

  useEffect(() => {
    filterProducts();
  }, [selectedCategory]);

  const loadData = async () => {
    setLoading(true);
    setError(null);
    try {
      const [categoriesData, productsData] = await Promise.all([
        fetchCategories(),
        fetchProducts(),
      ]);
      setCategories(categoriesData);
      setProducts(productsData);
    } catch (err) {
      setError(err.message || 'Failed to load products');
    } finally {
      setLoading(false);
    }
  };

  const filterProducts = async () => {
    if (!selectedCategory) {
      await loadData();
      return;
    }

    setLoading(true);
    setError(null);
    try {
      const filtered = await fetchProducts(selectedCategory);
      setProducts(filtered);
    } catch (err) {
      setError(err.message || 'Failed to filter products');
    } finally {
      setLoading(false);
    }
  };

  const handleCategoryChange = (categoryId) => {
    setSelectedCategory(categoryId);
  };

  const handleRetry = () => {
    loadData();
  };

  return (
    <div className="products-page">
      <section className="products-page__hero">
        <h1 className="products-page__title">Agricultural Products</h1>
        <p className="products-page__subtitle">
          Discover quality farm products from local farmers
        </p>
      </section>

      <CategoryFilter
        categories={categories}
        selectedCategory={selectedCategory}
        onCategoryChange={handleCategoryChange}
        loading={loading}
      />

      {loading && <Loading />}

      {error && <Error message={error} onRetry={handleRetry} />}

      {!loading && !error && (
        <>
          {products.length > 0 ? (
            <div className="products-page__grid">
              {products.map((product) => (
                <ProductCard key={product.id} product={product} />
              ))}
            </div>
          ) : (
            <div className="products-page__empty">
              <p>No products available in this category.</p>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default ProductsPage;
