import React, { useState, useEffect } from 'react';
import { api } from '../api/client';
import { MetricsResponse } from '../api/types';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts';

export function AnalyticsPage() {
  const [metricsData, setMetricsData] = useState<MetricsResponse | null>(null);

  useEffect(() => {
    api.getMetrics().then(res => {
      if (res.data) setMetricsData(res.data);
    });
  }, []);

  if (!metricsData) return <div className="p-8">Loading analytics...</div>;

  const { metrics } = metricsData;

  const statusData = [
    { name: 'Completed', value: metrics.jobs.completed, color: '#22c55e' },
    { name: 'Failed', value: metrics.jobs.failed, color: '#ef4444' },
    { name: 'Cancelled', value: metrics.jobs.cancelled, color: '#6b7280' },
  ].filter(d => d.value > 0);

  const providerData = Object.entries(metrics.system.provider_usage || {}).map(([name, value]) => ({
    name, value
  }));

  return (
    <div className="p-8 space-y-6">
      <h1 className="text-2xl font-bold tracking-tight">Analytics Dashboard</h1>
      
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 h-96">
          <h2 className="text-lg font-bold mb-6">Job Status Distribution</h2>
          {statusData.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={statusData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  paddingAngle={5}
                  dataKey="value"
                >
                  {statusData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip 
                  contentStyle={{ backgroundColor: '#1a1a25', borderColor: '#ffffff1a', borderRadius: '8px' }}
                  itemStyle={{ color: '#f0f0f5' }}
                />
              </PieChart>
            </ResponsiveContainer>
          ) : (
            <div className="h-full flex items-center justify-center text-text-muted">No data available</div>
          )}
        </div>

        <div className="bg-bg-card backdrop-blur-sm border border-border rounded-xl p-6 h-96">
          <h2 className="text-lg font-bold mb-6">Provider Usage</h2>
          {providerData.length > 0 ? (
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={providerData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#ffffff1a" vertical={false} />
                <XAxis dataKey="name" stroke="#8b8b9e" />
                <YAxis stroke="#8b8b9e" />
                <Tooltip 
                  contentStyle={{ backgroundColor: '#1a1a25', borderColor: '#ffffff1a', borderRadius: '8px' }}
                  cursor={{ fill: '#ffffff0a' }}
                />
                <Bar dataKey="value" fill="#6366f1" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <div className="h-full flex items-center justify-center text-text-muted">No data available</div>
          )}
        </div>
      </div>
    </div>
  );
}
