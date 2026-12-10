import type { MetricKey, User } from '#lib/data';
export type Placement = { slug: string; name: string; flag: string; kind: string; of: number; score: number; ranks: Partial<Record<MetricKey, number>> };
export type Profile = { generated: string; preview: boolean; user: User; placements: Placement[] };
