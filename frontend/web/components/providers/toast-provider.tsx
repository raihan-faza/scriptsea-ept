'use client'

import React, { createContext, useContext, useState, useCallback } from 'react'
import { AnimatePresence, motion } from 'framer-motion'
import Link from 'next/link'

interface Toast {
  id: string
  message: string
  walletId?: string
  duration?: number
}

interface ToastContextType {
  showToast: (message: string, walletId?: string, duration?: number) => void
  hideToast: (id: string) => void
}

const ToastContext = createContext<ToastContextType | undefined>(undefined)

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])

  const hideToast = useCallback((id: string) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  // Default duration is 0 (stays indefinitely until user dismisses or page changes)
  const showToast = useCallback((message: string, walletId?: string, duration = 0) => {
    const id = Math.random().toString(36).substring(2, 9)
    setToasts((prev) => [...prev, { id, message, walletId, duration }])

    if (duration > 0) {
      setTimeout(() => {
        hideToast(id)
      }, duration)
    }
  }, [hideToast])

  return (
    <ToastContext.Provider value={{ showToast, hideToast }}>
      {children}
      <div className="fixed top-6 left-1/2 -translate-x-1/2 z-50 flex flex-col gap-3 max-w-[90vw] sm:max-w-md w-full pointer-events-none">
        <AnimatePresence>
          {toasts.map((toast) => (
            <motion.div
              key={toast.id}
              initial={{ opacity: 0, y: -30, scale: 0.9 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: -20, scale: 0.95, transition: { duration: 0.15 } }}
              transition={{ type: "spring", stiffness: 350, damping: 24 }}
              className="pointer-events-auto flex items-center justify-between gap-3.5 rounded-2xl border-2 border-amber-500 bg-slate-950 p-4 shadow-[0_0_25px_rgba(245,158,11,0.25),0_20px_50px_rgba(0,0,0,0.6)] backdrop-blur-xl ring-2 ring-amber-500/20"
            >
              <div className="flex items-center gap-3.5 min-w-0">
                {/* High contrast Amber Warning icon */}
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-500 text-slate-950 font-bold border border-amber-400 shadow-sm">
                  <svg
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                    strokeWidth="2.5"
                    stroke="currentColor"
                    className="h-5 w-5"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z"
                    />
                  </svg>
                </div>
                <div className="text-white font-bold text-xs sm:text-sm leading-relaxed">
                  {toast.message}{" "}
                  {toast.walletId && (
                    <span className="block mt-1 sm:inline sm:mt-0">
                      <Link
                        href={`/wallets/${toast.walletId}/dashboard`}
                        className="text-cyan-400 hover:text-cyan-300 underline font-black transition decoration-cyan-400 decoration-2 hover:decoration-cyan-300"
                      >
                        click here
                      </Link>
                    </span>
                  )}
                </div>
              </div>
              
              {/* High contrast Close Button */}
              <button
                onClick={() => hideToast(toast.id)}
                className="text-slate-300 hover:text-white transition p-1.5 rounded-lg hover:bg-slate-900 border border-transparent hover:border-slate-800 shrink-0"
                aria-label="Close"
              >
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  fill="none"
                  viewBox="0 0 24 24"
                  strokeWidth="2.8"
                  stroke="currentColor"
                  className="h-4.5 w-4.5"
                >
                  <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </motion.div>
          ))}
        </AnimatePresence>
      </div>
    </ToastContext.Provider>
  )
}

export function useToast() {
  const context = useContext(ToastContext)
  if (context === undefined) {
    throw new Error('useToast must be used within a ToastProvider')
  }
  return context
}
