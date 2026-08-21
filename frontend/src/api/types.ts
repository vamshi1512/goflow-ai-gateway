export interface User {
  id: string;
  email: string;
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface Job {
  id: string;
  user_id: string;
  prompt: string;
  model: string;
  provider: string;
  priority: number;
  status: 'queued' | 'running' | 'completed' | 'failed' | 'cancelled';
  response?: string;
  error?: string;
  worker_id?: string;
  attempt_count: number;
  max_retries: number;
  duration_ms?: number;
  created_at: string;
  started_at?: string;
  completed_at?: string;
}

export interface JobListResponse {
  jobs: Job[];
  total: number;
  page: number;
  limit: number;
}

export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: { code: number; message: string };
  request_id?: string;
}

export interface Metrics {
  jobs: {
    total: number;
    queued: number;
    running: number;
    completed: number;
    failed: number;
    cancelled: number;
    avg_duration_ms: number;
    total_retries: number;
  };
  workers: {
    total: number;
    active: number;
    idle: number;
  };
  system: {
    queue_depth: number;
    uptime: string;
    provider_usage: Record<string, number>;
  };
}

export interface WorkerInfo {
  id: string;
  status: 'idle' | 'busy';
  job_id?: string;
}

export interface MetricsResponse {
  metrics: Metrics;
  workers: WorkerInfo[];
}

export interface CreateJobRequest {
  prompt: string;
  model?: string;
  provider?: string;
  priority?: number;
}
