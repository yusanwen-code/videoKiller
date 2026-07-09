export function Loading({ message = '加载中...' }: { message?: string }) {
  return (
    <div className="flex flex-col items-center justify-center p-12 text-[#86868b]">
      <div className="h-8 w-8 animate-spin rounded-full border-[2.5px] border-apple-gray-5 border-t-apple-blue" />
      <p className="mt-4 text-sm font-medium">{message}</p>
    </div>
  )
}
