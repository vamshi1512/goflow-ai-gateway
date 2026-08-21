import React, { useState, useEffect } from 'react';
import { api } from '../api/client';
import { useSSE } from '../api/sse';
import { Job, MetricsResponse } from '../api/types';
import { Activity, Layers, Cpu, Clock, CheckCircle2, Send, X } from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import toast from 'react-hot-toast';

export function DashboardPage() {
  const [metricsData, setMetricsData] = useState<MetricsResponse | null>(null);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [prompt, setPrompt] = useState('');
  const [model, setModel] = useState('gpt-3.5-turbo');
  const [priority, setPriority] = useState(1);
  const [submitting, setSubmitting] = useState(false);
  const [selectedJob, setSelectedJob] = useState<Job | null>(null);

  const fetchDashboardData = async () => {
    try {
      const [mRes, jRes] = await Promise.all([
        api.getMetrics(),
        api.getJobs(1, 10)
      ]);
      if (mRes.data) setMetricsData(mRes.data);
      if (jRes.data) setJobs(jRes.data.jobs);
    } catch (err) {
      console.error('Failed to fetch dashboard data', err);
    }
  };

  useEffect(() => {
    fetchDashboardData();
    const interval = setInterval(fetchDashboardData, 10000);
    return () => clearInterval(interval);
  }, []);

  useSSE((event, data) => {
    if (event === 'metrics_updated') {
      setMetricsData(data);
    } else if (event === 'job_created' || event === 'job_updated') {
      setJobs(prev => {
        const idx = prev.findIndex(j => j.id === data.id);
        if (idx >= 0) {
          const newJobs = [...prev];
          newJobs[idx] = data;
          return newJobs;
        }
        return [data, ...prev].slice(0, 10);
      });
      if (selectedJob?.id === data.id) {
        setSelectedJob(data);
      }
    }
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!prompt.trim()) return;
    setSubmitting(true);
    try {
      await api.createJob({ prompt, model, priority });
      toast.success('Job queued successfully');
      setPrompt('');
    } catch (err: any) {
      toast.error(err.response?.data?.error?.message || 'Failed to create job');
    } finally {
      setSubmitting(false);
    }
  };

  const handleCancelJob = async (id: string) => {
    try {
      await api.cancelJob(id);
      toast.success('Job cancelled');
      setSelectedJob(null);
    } catch (err) {
      toast.error('Failed to cancel job');
    }
  };

  const statusColors = {
    queued: 'bg-info/20 text-info border-info/30',
    running: 'bg-warning/20 text-warning border-warning/30',
    completed: 'bg-success/20 text-success border-success/30',
    failed: 'bg-error/20 text-error border-error/30',
    cancelled: 'bg-gray-500/20 text-gray-400 border-gray-500/30'
  };

  const { metrics, workers } = metricsData || { 
    metrics: { jobs: { total: 0, queued: 0, running: 0, completed: 0, failed: 0, cancelled: 0, avg_duration_ms: 0, total_retries: 0 }, workers: { total: 0, active: 0, idle: 0 }, system: { queue_depth: 0, uptime: '', provider_usage: {} } },
    workers: [] 
  };

  const successRate = metrics.jobs.total > 0 
    ? Math.round((metrics.jobs.completed / metrics.jobs.total) * 100) 
    : 0;

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold tracking-tight">System Overview</h1>
      </div>

      {/* Metrics Grid */}
      <div className="grid grid-cols-1 md:grid-cols-5 gap-6">
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 flex flex-col justify-between hover:border-border-hover transition-colors">
          <div className="flex items-center gap-3 text-text-secondary mb-4">
            <Activity className="w-5 h-5 text-accent" />
            <span className="font-medium text-sm">Total Requests</span>
          </div>
          <div className="text-3xl font-bold">{metrics.jobs.total}</div>
        </div>
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 flex flex-col justify-between hover:border-border-hover transition-colors">
          <div className="flex items-center gap-3 text-text-secondary mb-4">
            <Layers className="w-5 h-5 text-info" />
            <span className="font-medium text-sm">Queue Depth</span>
          </div>
          <div className="text-3xl font-bold">{metrics.system.queue_depth}</div>
        </div>
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 flex flex-col justify-between hover:border-border-hover transition-colors">
          <div className="flex items-center gap-3 text-text-secondary mb-4">
            <Cpu className="w-5 h-5 text-warning" />
            <span className="font-medium text-sm">Active Workers</span>
          </div>
          <div className="text-3xl font-bold">{metrics.workers.active} / {metrics.workers.total}</div>
        </div>
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 flex flex-col justify-between hover:border-border-hover transition-colors">
          <div className="flex items-center gap-3 text-text-secondary mb-4">
            <Clock className="w-5 h-5 text-purple-400" />
            <span className="font-medium text-sm">Avg Latency</span>
          </div>
          <div className="text-3xl font-bold">{metrics.jobs.avg_duration_ms}ms</div>
        </div>
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 flex flex-col justify-between hover:border-border-hover transition-colors">
          <div className="flex items-center gap-3 text-text-secondary mb-4">
            <CheckCircle2 className="w-5 h-5 text-success" />
            <span className="font-medium text-sm">Success Rate</span>
          </div>
          <div className="text-3xl font-bold">{successRate}%</div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Composer */}
        <div className="lg:col-span-1 space-y-6">
          <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6">
            <h2 className="text-lg font-bold mb-4">Prompt Composer</h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-text-secondary mb-1">Model</label>
                <select
                  value={model}
                  onChange={(e) => setModel(e.target.value)}
                  className="w-full bg-bg-tertiary border border-border focus:border-accent rounded-lg px-3 py-2 text-text-primary outline-none"
                >
                  <option value="gpt-3.5-turbo">gpt-3.5-turbo</option>
                  <option value="gpt-4">gpt-4</option>
                  <option value="mock-gpt-4">mock-gpt-4</option>
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-text-secondary mb-1">Priority (1-10)</label>
                <input
                  type="range"
                  min="1" max="10"
                  value={priority}
                  onChange={(e) => setPriority(parseInt(e.target.value))}
                  className="w-full accent-accent"
                />
                <div className="text-right text-xs text-text-muted">{priority}</div>
              </div>
              <div>
                <label className="block text-sm font-medium text-text-secondary mb-1">Prompt</label>
                <textarea
                  required
                  rows={4}
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                  className="w-full bg-bg-tertiary border border-border focus:border-accent rounded-lg px-3 py-2 text-text-primary outline-none resize-none"
                  placeholder="Enter your prompt here..."
                />
              </div>
              <motion.button
                whileHover={{ scale: 1.02 }}
                whileTap={{ scale: 0.98 }}
                type="submit"
                disabled={submitting}
                className="w-full bg-gradient-to-r from-accent to-purple-600 hover:from-accent-hover hover:to-purple-500 text-white rounded-lg px-4 py-2 font-medium flex items-center justify-center gap-2 shadow-lg shadow-accent/20 disabled:opacity-50"
              >
                {submitting ? 'Queuing...' : <><Send className="w-4 h-4" /> Run Prompt</>}
              </motion.button>
            </form>
          </div>

          {/* Workers */}
          <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6">
            <h2 className="text-lg font-bold mb-4">Worker Pool</h2>
            <div className="grid grid-cols-2 gap-3">
              {workers.map(w => (
                <div key={w.id} className={`p-3 rounded-lg border flex flex-col items-center justify-center gap-2 ${w.status === 'busy' ? 'bg-warning/10 border-warning/30' : 'bg-bg-tertiary border-border'}`}>
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-mono text-text-secondary">{w.id.substring(0, 8)}</span>
                    <span className="relative flex h-2 w-2">
                      {w.status === 'busy' && <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-warning opacity-75"></span>}
                      <span className={`relative inline-flex rounded-full h-2 w-2 ${w.status === 'busy' ? 'bg-warning' : 'bg-success'}`}></span>
                    </span>
                  </div>
                  <span className="text-xs font-medium uppercase tracking-wider">{w.status}</span>
                </div>
              ))}
              {workers.length === 0 && <div className="col-span-2 text-center text-sm text-text-muted py-4">No workers available</div>}
            </div>
          </div>
        </div>

        {/* Live Job Queue */}
        <div className="lg:col-span-2">
          <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl overflow-hidden flex flex-col h-full">
            <div className="p-6 border-b border-border flex justify-between items-center">
              <h2 className="text-lg font-bold">Live Job Queue</h2>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-sm text-left">
                <thead className="text-xs text-text-secondary uppercase bg-bg-tertiary/50">
                  <tr>
                    <th className="px-6 py-3">Prompt</th>
                    <th className="px-6 py-3">Model</th>
                    <th className="px-6 py-3">Status</th>
                    <th className="px-6 py-3">Duration</th>
                  </tr>
                </thead>
                <tbody>
                  {jobs.map(job => (
                    <tr 
                      key={job.id} 
                      onClick={() => setSelectedJob(job)}
                      className="border-b border-border hover:bg-bg-tertiary/50 cursor-pointer transition-colors"
                    >
                      <td className="px-6 py-4 font-medium max-w-[200px] truncate">{job.prompt}</td>
                      <td className="px-6 py-4 text-text-secondary">{job.model}</td>
                      <td className="px-6 py-4">
                        <span className={`px-2.5 py-1 rounded-full text-xs font-medium border ${statusColors[job.status]}`}>
                          {job.status}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-text-secondary">
                        {job.duration_ms ? `${job.duration_ms}ms` : '-'}
                      </td>
                    </tr>
                  ))}
                  {jobs.length === 0 && (
                    <tr>
                      <td colSpan={4} className="px-6 py-8 text-center text-text-muted">No jobs in queue</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      {/* Job Detail Panel */}
      <AnimatePresence>
        {selectedJob && (
          <motion.div 
            initial={{ opacity: 0, x: 100 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: 100 }}
            className="fixed inset-y-0 right-0 w-full md:w-96 bg-bg-card backdrop-blur-xl border-l border-border shadow-2xl p-6 overflow-y-auto z-50"
          >
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-lg font-bold">Job Details</h3>
              <button onClick={() => setSelectedJob(null)} className="p-1 hover:bg-bg-tertiary rounded-lg text-text-secondary">
                <X className="w-5 h-5" />
              </button>
            </div>
            
            <div className="space-y-6">
              <div>
                <div className="text-xs text-text-secondary mb-1">Status</div>
                <span className={`px-2.5 py-1 rounded-full text-xs font-medium border ${statusColors[selectedJob.status]}`}>
                  {selectedJob.status}
                </span>
              </div>
              
              <div>
                <div className="text-xs text-text-secondary mb-1">ID</div>
                <div className="font-mono text-sm">{selectedJob.id}</div>
              </div>

              <div>
                <div className="text-xs text-text-secondary mb-1">Model</div>
                <div className="text-sm">{selectedJob.model}</div>
              </div>

              <div>
                <div className="text-xs text-text-secondary mb-1">Prompt</div>
                <div className="bg-bg-tertiary p-3 rounded-lg text-sm border border-border whitespace-pre-wrap">{selectedJob.prompt}</div>
              </div>

              {selectedJob.response && (
                <div>
                  <div className="text-xs text-text-secondary mb-1">Response</div>
                  <div className="bg-bg-tertiary p-3 rounded-lg text-sm border border-border whitespace-pre-wrap">{selectedJob.response}</div>
                </div>
              )}

              {selectedJob.error && (
                <div>
                  <div className="text-xs text-text-secondary mb-1 text-error">Error</div>
                  <div className="bg-error/10 text-error p-3 rounded-lg text-sm border border-error/30 whitespace-pre-wrap">{selectedJob.error}</div>
                </div>
              )}

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <div className="text-xs text-text-secondary mb-1">Created At</div>
                  <div className="text-sm">{new Date(selectedJob.created_at).toLocaleString()}</div>
                </div>
                {selectedJob.duration_ms && (
                  <div>
                    <div className="text-xs text-text-secondary mb-1">Duration</div>
                    <div className="text-sm">{selectedJob.duration_ms}ms</div>
                  </div>
                )}
              </div>

              {(selectedJob.status === 'queued' || selectedJob.status === 'running') && (
                <button
                  onClick={() => handleCancelJob(selectedJob.id)}
                  className="w-full py-2 bg-error/10 text-error hover:bg-error/20 rounded-lg text-sm font-medium transition-colors border border-error/30"
                >
                  Cancel Job
                </button>
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
