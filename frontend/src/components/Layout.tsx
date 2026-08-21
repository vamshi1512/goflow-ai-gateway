import React from 'react';
import { Outlet, NavLink } from 'react-router-dom';
import { LayoutDashboard, ListTodo, BarChart3, LogOut, Moon, Sun, Activity } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useTheme } from '../context/ThemeContext';

export function Layout() {
  const { user, logout } = useAuth();
  const { theme, toggleTheme } = useTheme();

  return (
    <div className="flex h-screen overflow-hidden bg-bg-primary text-text-primary">
      {/* Sidebar */}
      <aside className="w-64 flex flex-col border-r border-border bg-bg-card backdrop-blur-sm">
        <div className="p-6 flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-accent flex items-center justify-center text-white">
            <Activity className="w-5 h-5" />
          </div>
          <span className="text-xl font-bold tracking-tight">GoFlow</span>
        </div>

        <nav className="flex-1 px-4 py-4 space-y-1">
          <NavLink
            to="/"
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2 rounded-lg transition-colors ${
                isActive ? 'bg-bg-tertiary text-accent' : 'hover:bg-bg-tertiary/50 text-text-secondary hover:text-text-primary'
              }`
            }
          >
            <LayoutDashboard className="w-5 h-5" />
            <span className="font-medium">Dashboard</span>
          </NavLink>
          <NavLink
            to="/jobs"
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2 rounded-lg transition-colors ${
                isActive ? 'bg-bg-tertiary text-accent' : 'hover:bg-bg-tertiary/50 text-text-secondary hover:text-text-primary'
              }`
            }
          >
            <ListTodo className="w-5 h-5" />
            <span className="font-medium">Jobs</span>
          </NavLink>
          <NavLink
            to="/analytics"
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2 rounded-lg transition-colors ${
                isActive ? 'bg-bg-tertiary text-accent' : 'hover:bg-bg-tertiary/50 text-text-secondary hover:text-text-primary'
              }`
            }
          >
            <BarChart3 className="w-5 h-5" />
            <span className="font-medium">Analytics</span>
          </NavLink>
        </nav>

        <div className="p-4 border-t border-border">
          <div className="flex items-center justify-between mb-4 px-2">
            <div className="flex flex-col">
              <span className="text-sm font-medium text-text-primary truncate">{user?.email}</span>
            </div>
            <button
              onClick={toggleTheme}
              className="p-2 rounded-lg hover:bg-bg-tertiary text-text-secondary transition-colors"
            >
              {theme === 'dark' ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
            </button>
          </div>
          <button
            onClick={logout}
            className="w-full flex items-center justify-center gap-2 px-4 py-2 rounded-lg bg-bg-tertiary hover:bg-red-500/10 hover:text-red-500 text-text-secondary transition-colors"
          >
            <LogOut className="w-4 h-4" />
            <span>Logout</span>
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 overflow-y-auto">
        <Outlet />
      </main>
    </div>
  );
}
