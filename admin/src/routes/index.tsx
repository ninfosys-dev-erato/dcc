import { createFileRoute } from '@tanstack/react-router'
import { TestDashboard } from '../components/TestDashboard'

export const Route = createFileRoute('/')({
  component: Index,
})

function Index() {
  return (
    <div className="min-h-screen bg-gray-50">
      <div className="container mx-auto py-8">
        <TestDashboard />
      </div>
    </div>
  )
}