import React, { useEffect, useState } from 'react';
import { useAuth } from '../auth/AuthContext';
import { CatalogItem, fetchCatalog, addFavorite, removeFavorite } from '../api/favorites';

const Favorites: React.FC = () => {
  const { user } = useAuth();
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [error, setError] = useState('');

  const load = () =>
    fetchCatalog()
      .then(setItems)
      .catch((e) => setError(e.message));

  useEffect(() => {
    if (user) load();
  }, [user]);

  const toggle = async (it: CatalogItem) => {
    try {
      if (it.is_favorite) await removeFavorite(it.id);
      else await addFavorite(it.id);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  if (!user) {
    return <p className="p-6">Please log in as a tourist to use favorites.</p>;
  }

  const saved = items.filter((i) => i.is_favorite);

  const Card = ({ it }: { it: CatalogItem }) => (
    <div className="flex items-center justify-between rounded-lg border p-4 shadow-sm">
      <div>
        <div className="font-semibold">{it.title}</div>
        <div className="text-sm text-gray-600">
          {it.city} · {(it.base_price_minor / 100).toLocaleString()} ₸
        </div>
      </div>
      <button
        onClick={() => toggle(it)}
        className="text-2xl"
        title={it.is_favorite ? 'Remove from favorites' : 'Add to favorites'}
      >
        {it.is_favorite ? '♥' : '♡'}
      </button>
    </div>
  );

  return (
    <div className="mx-auto max-w-3xl space-y-8 p-6">
      {error && <p className="text-red-600">{error}</p>}

      <section>
        <h2 className="mb-3 text-xl font-bold">My favorites ({saved.length})</h2>
        <div className="space-y-3">
          {saved.length === 0 && <p className="text-gray-600">Nothing saved yet.</p>}
          {saved.map((it) => <Card key={it.id} it={it} />)}
        </div>
      </section>

      <section>
        <h2 className="mb-3 text-xl font-bold">All excursions</h2>
        <div className="space-y-3">
          {items.map((it) => <Card key={it.id} it={it} />)}
        </div>
      </section>
    </div>
  );
};

export default Favorites;