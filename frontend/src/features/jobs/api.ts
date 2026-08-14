import { apiRequest, postJson, withQuery } from '../../api/client';
import type { DeletePreview, Job, JobList } from '../../api/types';

export type JobListParams = {
  page: number;
  size: number;
  q?: string;
  sort?: string;
  status?: string;
  workflow?: string;
};

export const jobKeys = {
  all: ['jobs'] as const,
  detail: (id: number) => ['jobs', 'detail', id] as const,
  list: (query: string) => ['jobs', 'list', query] as const,
};

export function listJobs(params: JobListParams): Promise<JobList> {
  return apiRequest<JobList>(withQuery('/jobs', params));
}

export function getJob(id: number): Promise<Job> {
  return apiRequest<Job>(`/jobs/${id}`);
}

export function cancelJob(id: number): Promise<void> {
  return postJson(`/jobs/${id}/cancel`);
}

export function getJobDeletePreview(id: number): Promise<DeletePreview> {
  return apiRequest<DeletePreview>(`/jobs/${id}/delete-preview`);
}
