import React, { useState } from 'react'
import { 
  Grid, 
  Column,
  Loading,
  Button,
  Select,
  SelectItem,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  InlineNotification
} from '@carbon/react'
import { Filter } from '@carbon/icons-react'
import { NoticeCard } from './NoticeCard'
import { 
  useActiveNotices, 
  useUrgentNotices,
  useNotices
} from '../hooks/useNotices'
import { NoticeCategory, NoticePriority } from '../lib/graphql'

export const NoticesList: React.FC = () => {
  const [selectedCategory, setSelectedCategory] = useState<NoticeCategory | ''>('')
  const [selectedPriority, setSelectedPriority] = useState<NoticePriority | ''>('')
  const [showFilters, setShowFilters] = useState(false)

  // Queries
  const { data: activeNoticesData, isLoading: isLoadingActive, error: activeError } = useActiveNotices()
  const { data: urgentNoticesData, isLoading: isLoadingUrgent, error: urgentError } = useUrgentNotices()
  
  const filter = {
    ...(selectedCategory && { category: selectedCategory }),
    ...(selectedPriority && { priority: selectedPriority }),
    isActive: true
  }
  
  const { data: filteredNoticesData, isLoading: isLoadingFiltered, error: filteredError } = useNotices(
    Object.keys(filter).length > 1 ? filter : undefined,
    50,
    0
  )

  const activeNotices = activeNoticesData?.activeNotices || []
  const urgentNotices = urgentNoticesData?.urgentNotices || []
  const filteredNotices = filteredNoticesData?.notices || []

  const displayNotices = Object.keys(filter).length > 1 ? filteredNotices : activeNotices

  if (isLoadingActive || isLoadingUrgent || isLoadingFiltered) {
    return (
      <div className="flex justify-center items-center h-64">
        <Loading description="Loading notices..." />
      </div>
    )
  }

  if (activeError || urgentError || filteredError) {
    return (
      <InlineNotification
        kind="error"
        title="Error loading notices"
        subtitle="Please try again later or contact support."
      />
    )
  }

  return (
    <Grid>
      <Column lg={16} md={8} sm={4}>
        <div className="mb-6">
          <div className="flex justify-between items-center mb-4">
            <h1 className="text-3xl font-bold text-gray-900">
              Government Notices
            </h1>
            <Button
              kind="ghost"
              renderIcon={Filter}
              onClick={() => setShowFilters(!showFilters)}
            >
              {showFilters ? 'Hide Filters' : 'Show Filters'}
            </Button>
          </div>

          {showFilters && (
            <div className="bg-white p-4 rounded-lg shadow-sm mb-6">
              <Grid>
                <Column lg={8} md={4} sm={4}>
                  <Select
                    id="category-filter"
                    labelText="Filter by Category"
                    value={selectedCategory}
                    onChange={(e) => setSelectedCategory(e.target.value as NoticeCategory)}
                  >
                    <SelectItem value="" text="All Categories" />
                    <SelectItem value={NoticeCategory.GENERAL} text="General" />
                    <SelectItem value={NoticeCategory.URGENT} text="Urgent" />
                    <SelectItem value={NoticeCategory.PUBLIC_NOTICE} text="Public Notice" />
                    <SelectItem value={NoticeCategory.TENDER} text="Tender" />
                    <SelectItem value={NoticeCategory.RECRUITMENT} text="Recruitment" />
                    <SelectItem value={NoticeCategory.EVENT} text="Event" />
                    <SelectItem value={NoticeCategory.POLICY} text="Policy" />
                    <SelectItem value={NoticeCategory.SERVICE_UPDATE} text="Service Update" />
                  </Select>
                </Column>
                <Column lg={8} md={4} sm={4}>
                  <Select
                    id="priority-filter"
                    labelText="Filter by Priority"
                    value={selectedPriority}
                    onChange={(e) => setSelectedPriority(e.target.value as NoticePriority)}
                  >
                    <SelectItem value="" text="All Priorities" />
                    <SelectItem value={NoticePriority.CRITICAL} text="Critical" />
                    <SelectItem value={NoticePriority.HIGH} text="High" />
                    <SelectItem value={NoticePriority.MEDIUM} text="Medium" />
                    <SelectItem value={NoticePriority.LOW} text="Low" />
                  </Select>
                </Column>
              </Grid>
              <div className="mt-4">
                <Button
                  kind="secondary"
                  size="sm"
                  onClick={() => {
                    setSelectedCategory('')
                    setSelectedPriority('')
                  }}
                >
                  Clear Filters
                </Button>
              </div>
            </div>
          )}

          <Tabs>
            <TabList>
              <Tab>All Active Notices ({displayNotices.length})</Tab>
              <Tab>Urgent Notices ({urgentNotices.length})</Tab>
            </TabList>
            <TabPanels>
              <TabPanel>
                <div className="space-y-4">
                  {displayNotices.length === 0 ? (
                    <div className="text-center py-12">
                      <p className="text-gray-500 text-lg">
                        No notices found matching your criteria.
                      </p>
                    </div>
                  ) : (
                    displayNotices.map((notice) => (
                      <NoticeCard key={notice.id} notice={notice} />
                    ))
                  )}
                </div>
              </TabPanel>
              <TabPanel>
                <div className="space-y-4">
                  {urgentNotices.length === 0 ? (
                    <div className="text-center py-12">
                      <p className="text-gray-500 text-lg">
                        No urgent notices at this time.
                      </p>
                    </div>
                  ) : (
                    urgentNotices.map((notice) => (
                      <NoticeCard key={notice.id} notice={notice} />
                    ))
                  )}
                </div>
              </TabPanel>
            </TabPanels>
          </Tabs>
        </div>
      </Column>
    </Grid>
  )
}