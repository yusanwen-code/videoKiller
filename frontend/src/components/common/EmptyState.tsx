import type { LucideIcon } from 'lucide-react'

interface EmptyStateProps {
  icon?: LucideIcon
  title: string
  description?: string
  action?: React.ReactNode
}

export function EmptyState({ icon: Icon, title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center rounded-apple-xl border border-dashed border-[#d1d1d6] bg-white/50 p-14 text-center">
      {Icon && <Icon className="h-12 w-12 text-[#c7c7cc]" strokeWidth={1.5} />}
      <h3 className="mt-4 text-base font-semibold text-[#1d1d1f]">{title}</h3>
      {description && <p className="mt-1.5 text-sm text-[#86868b]">{description}</p>}
      {action && <div className="mt-6">{action}</div>}
    </div>
  )
}
