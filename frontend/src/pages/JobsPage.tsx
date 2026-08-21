import React, { useState, useEffect } from 'react';
import { api } from '../api/client';
import { Job } from '../api/types';

export function JobsPage() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  const fetchJobs = async () => {
    setLoading(true);
    try {
      const res = await api.getJobs(page, 20);
      if (res.data) {
        setJobs(res.data.jobs);
        setTotal(res.data.total);
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchJobs();
  }, [page]);

  const statusColors = {
    queued: 'bg-info/20 text-info border-info/30',
    running: 'bg-warning/20 text-warning border-warning/30',
    completed: 'bg-success/20 text-success border-success/30',
    failed: 'bg-error/20 text-error border-error/30',
    cancelled: 'bg-gray-500/20 text-gray-400 border-gray-500/30'
  };

  return (
    <div className="p-8 space-y-6">
      <h1 className="text-2xl font-bold tracking-tight">All Jobs</h1>

      <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="text-xs text-text-secondary uppercase bg-bg-tertiary/50">
              <tr>
                <th className="px-6 py-3">ID</th>
                <th className="px-6 py-3">Prompt</th>
                <th className="px-6 py-3">Model</th>
                <th className="px-6 py-3">Status</th>
                <th className="px-6 py-3">Date</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={5} className="px-6 py-8 text-center">Loading...</td></tr>
              ) : jobs.map(job => (
                <tr key={job.id} className="border-b border-border hover:bg-bg-tertiary/50 transition-colors">
                  <td className="px-6 py-4 font-mono text-xs">{job.id.substring(0, 8)}...</td>
                  <td className="px-6 py-4 font-medium max-w-[300px] truncate">{job.prompt}</td>
                  <td className="px-6 py-4 text-text-secondary">{job.model}</td>
                  <td className="px-6 py-4">
                    <span className={`px-2.5 py-1 rounded-full text-xs font-medium border ${statusColors[job.status]}`}>
                      {job.status}
                    </span>
                  </td>
                  <td className="px-6 py-4 text-text-secondary">
                    {new Date(job.created_at).toLocaleString()}
                  </td>
                </tr>
              ))}
              {!loading && jobs.length === 0 && (
                <tr><td colSpan={5} className="px-6 py-8 text-center text-text-muted">No jobs found</td></tr>
              )}
            </tbody>
          </table>
        </div>
        <div className="p-4 border-t border-border flex justify-between items-center">
          <span className="text-sm text-text-secondary">Total: {total}</span>
          <div className="flex gap-2">
            <button 
              disabled={page === 1} 
              onClick={() => setPage(p => p - 1)}
              className="px-3 py-1 bg-bg-tertiary rounded border border-border disabled:opacity-50 text-sm"
            >
              Prev
            </button>
            <button 
              disabled={jobs.length < 20} 
              onClick={() => setPage(p => p + 1)}
              className="px-3 py-1 bg-bg-tertiary rounded border border-border disabled:opacity-50 text-sm"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
