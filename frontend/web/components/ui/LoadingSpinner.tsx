'use client'

import React from 'react'
import Navbar from '@/components/Navbar'

interface LoadingSpinnerProps {
  message?: string
  fullPage?: boolean
}

export default function LoadingSpinner({ message = 'Loading...', fullPage = true }: LoadingSpinnerProps) {
  const content = (
    <div className="flex flex-col items-center justify-center py-20 px-4 text-center">
      <div className="h-16 w-16 mb-6 rounded-full border-4 border-slate-800 border-t-cyan-400 animate-spin"></div>
      <p className="text-sm font-semibold tracking-widest uppercase text-slate-400 animate-pulse">
        {message}
      </p>
    </div>
  )

  if (fullPage) {
    return (
      <main className="min-h-screen bg-slate-950 text-slate-100 flex flex-col">
        <Navbar />
        <div className="flex-1 flex items-center justify-center">
          {content}
        </div>
      </main>
    )
  }

  return content
}
