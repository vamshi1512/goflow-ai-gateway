import axios from 'axios';
import { AuthResponse, User, Job, JobListResponse, MetricsResponse, CreateJobRequest, APIResponse } from './types';

const client = axios.create({
  baseURL: '/api',
});

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('goflow_token');
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

client.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('goflow_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const api = {
  register: (email: string, password: string): Promise<APIResponse<AuthResponse>> => 
    client.post('/auth/register', { email, password }),
  
  login: (email: string, password: string): Promise<APIResponse<AuthResponse>> => 
    client.post('/auth/login', { email, password }),
  
  getMe: (): Promise<APIResponse<User>> => 
    client.get('/auth/me'),
  
  createJob: (req: CreateJobRequest): Promise<APIResponse<Job>> => 
    client.post('/jobs', req),
  
  getJobs: (page = 1, limit = 10): Promise<APIResponse<JobListResponse>> => 
    client.get('/jobs', { params: { page, limit } }),
  
  getJob: (id: string): Promise<APIResponse<Job>> => 
    client.get(`/jobs/${id}`),
  
  cancelJob: (id: string): Promise<APIResponse<Job>> => 
    client.post(`/jobs/${id}/cancel`),
  
  getMetrics: (): Promise<APIResponse<MetricsResponse>> => 
    client.get('/metrics'),
  
  getHealth: (): Promise<any> => 
    client.get('/health'),
};
