import { apiFetch } from './client';

export interface CatalogItem {
  id: number;
  title: string;
  city: string;
  base_price_minor: number;
  avg_rating: number;
  is_favorite: boolean;
}

export const fetchCatalog = () => apiFetch<CatalogItem[]>('/favorites/catalog');

export const addFavorite = (excursionId: number) =>
  apiFetch<{ status: string }>('/favorites', {
    method: 'POST',
    body: JSON.stringify({ excursion_id: excursionId }),
  });

export const removeFavorite = (excursionId: number) =>
  apiFetch<void>(`/favorites/${excursionId}`, { method: 'DELETE' });