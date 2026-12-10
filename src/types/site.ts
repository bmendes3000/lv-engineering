export type CategoryId =
  | 'code'
  | 'kubernetes'
  | 'cloud'
  | 'ai'
  | 'architecture'
  | 'stablecoins';

export interface Category {
  id: CategoryId;
  label: string;
  description: string;
  href: string;
  accent: string;
}
