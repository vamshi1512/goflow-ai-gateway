import { useEffect, useRef } from 'react';

export function useSSE(onEvent: (event: string, data: any) => void) {
  const eventSourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    let reconnectTimeout: ReturnType<typeof setTimeout>;
    let backoff = 1000;

    const connect = () => {
      const token = localStorage.getItem('goflow_token');
      if (!token) return;

      const url = `/api/events?token=${token}`;
      const es = new EventSource(url);
      eventSourceRef.current = es;

      es.onopen = () => {
        backoff = 1000;
        console.log('SSE connected');
      };

      const handleEvent = (e: MessageEvent) => {
        try {
          const data = JSON.parse(e.data);
          onEvent(data.type, data.payload);
        } catch (err) {
          console.error('Error parsing SSE data', err);
        }
      };

      es.addEventListener('job_created', handleEvent);
      es.addEventListener('job_updated', handleEvent);
      es.addEventListener('metrics_updated', handleEvent);
      es.addEventListener('worker_updated', handleEvent);

      es.onerror = () => {
        console.error('SSE error, reconnecting...');
        es.close();
        reconnectTimeout = setTimeout(connect, backoff);
        backoff = Math.min(backoff * 2, 30000);
      };
    };

    connect();

    return () => {
      clearTimeout(reconnectTimeout);
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }
    };
  }, [onEvent]);
}
