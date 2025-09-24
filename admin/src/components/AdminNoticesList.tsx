import React, { useState } from 'react'
import {
  Grid,
  Column,
  Button,
  DataTable,
  Table,
  TableHead,
  TableRow,
  TableHeader,
  TableBody,
  TableCell,
  Tag,
  Modal,
  InlineNotification,
  Loading,
  Pagination
} from '@carbon/react'
import { Add, Edit, TrashCan, View } from '@carbon/icons-react'
import { NoticeCard } from './NoticeCard'
import { NoticeForm } from './NoticeForm'
import {
  useNotices,
  useCreateNotice,
  useUpdateNotice,
  useDeleteNotice,
  useToggleNoticeStatus
} from '../hooks/useNotices'
import { Notice, NewNotice, UpdateNotice, NoticePriority } from '../lib/graphql'

export const AdminNoticesList: React.FC = () => {
  const [currentPage, setCurrentPage] = useState(1)
  const [pageSize] = useState(10)
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false)
  const [isEditModalOpen, setIsEditModalOpen] = useState(false)
  const [isViewModalOpen, setIsViewModalOpen] = useState(false)
  const [selectedNotice, setSelectedNotice] = useState<Notice | null>(null)
  const [deleteNoticeId, setDeleteNoticeId] = useState<string | null>(null)

  // Queries and mutations
  const { data: noticesData, isLoading, error } = useNotices(
    undefined,
    pageSize,
    (currentPage - 1) * pageSize
  )
  const createMutation = useCreateNotice()
  const updateMutation = useUpdateNotice()
  const deleteMutation = useDeleteNotice()
  const toggleStatusMutation = useToggleNoticeStatus()

  const notices = noticesData?.notices || []
  const totalItems = 100 // This should come from the backend

  const isNewNotice = (notice: NewNotice | UpdateNotice): notice is NewNotice => 'publishedBy' in notice
  const isUpdateNotice = (notice: NewNotice | UpdateNotice): notice is UpdateNotice => 'id' in notice

  const handleCreate = async (data: NewNotice | UpdateNotice) => {
    if (!isNewNotice(data)) {
      console.error('Invalid create payload received')
      return
    }
    try {
      await createMutation.mutateAsync(data)
      setIsCreateModalOpen(false)
    } catch (error) {
      console.error('Failed to create notice:', error)
    }
  }

  const handleUpdate = async (data: NewNotice | UpdateNotice) => {
    if (!isUpdateNotice(data)) {
      console.error('Invalid update payload received')
      return
    }
    try {
      await updateMutation.mutateAsync(data)
      setIsEditModalOpen(false)
      setSelectedNotice(null)
    } catch (error) {
      console.error('Failed to update notice:', error)
    }
  }

  const handleDelete = async (id: string) => {
    try {
      await deleteMutation.mutateAsync(id)
      setDeleteNoticeId(null)
    } catch (error) {
      console.error('Failed to delete notice:', error)
    }
  }

  const handleToggleStatus = async (id: string) => {
    try {
      await toggleStatusMutation.mutateAsync(id)
    } catch (error) {
      console.error('Failed to toggle notice status:', error)
    }
  }

  const getPriorityColor = (priority: NoticePriority) => {
    switch (priority) {
      case NoticePriority.CRITICAL: return 'red'
      case NoticePriority.HIGH: return 'magenta'
      case NoticePriority.MEDIUM: return 'warm-gray'
      case NoticePriority.LOW: return 'green'
      default: return 'gray'
    }
  }

  const formatDate = (dateString: string) => {
    if (!dateString) return 'N/A'
    try {
      return new Date(dateString).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric'
      })
    } catch {
      return 'Invalid Date'
    }
  }

  if (isLoading) {
    return (
      <div className="flex justify-center items-center h-64">
        <Loading description="Loading notices..." />
      </div>
    )
  }

  if (error) {
    return (
      <InlineNotification
        kind="error"
        title="Error loading notices"
        subtitle="Please try again later or contact support."
      />
    )
  }

  const headers = [
    { key: 'title', header: 'Title' },
    { key: 'category', header: 'Category' },
    { key: 'priority', header: 'Priority' },
    { key: 'status', header: 'Status' },
    { key: 'publishedBy', header: 'Published By' },
    { key: 'publishedAt', header: 'Published Date' },
    { key: 'actions', header: 'Actions' }
  ]

  const rows = notices.map((notice) => ({
    id: notice.id,
    title: notice.title,
    category: notice.category,
    priority: (
      <Tag type={getPriorityColor(notice.priority)} size="sm">
        {notice.priority}
      </Tag>
    ),
    status: (
      <Tag type={notice.isActive ? 'green' : 'gray'} size="sm">
        {notice.isActive ? 'Active' : 'Inactive'}
      </Tag>
    ),
    publishedBy: notice.publishedBy,
    publishedAt: formatDate(notice.publishedAt),
    actions: (
      <div className="flex gap-2">
        <Button
          kind="ghost"
          size="sm"
          renderIcon={View}
          iconDescription="View"
          onClick={() => {
            setSelectedNotice(notice)
            setIsViewModalOpen(true)
          }}
        />
        <Button
          kind="ghost"
          size="sm"
          renderIcon={Edit}
          iconDescription="Edit"
          onClick={() => {
            setSelectedNotice(notice)
            setIsEditModalOpen(true)
          }}
        />
        <Button
          kind="ghost"
          size="sm"
          renderIcon={TrashCan}
          iconDescription="Delete"
          onClick={() => setDeleteNoticeId(notice.id)}
        />
      </div>
    )
  }))

  return (
    <Grid>
      <Column lg={16} md={8} sm={4}>
        <div className="mb-6">
          <div className="flex justify-between items-center mb-4">
            <h1 className="text-3xl font-bold text-gray-900">
              Manage Notices
            </h1>
            <Button
              kind="primary"
              renderIcon={Add}
              onClick={() => setIsCreateModalOpen(true)}
            >
              Create Notice
            </Button>
          </div>

          <DataTable rows={rows} headers={headers}>
            {({ rows, headers, getTableProps, getHeaderProps, getRowProps }) => (
              <Table {...getTableProps()}>
                <TableHead>
                  <TableRow>
                    {headers.map((header) => (
                      <TableHeader {...getHeaderProps({ header })} key={header.key}>
                        {header.header}
                      </TableHeader>
                    ))}
                  </TableRow>
                </TableHead>
                <TableBody>
                  {rows.map((row) => (
                    <TableRow {...getRowProps({ row })} key={row.id}>
                      {row.cells.map((cell) => (
                        <TableCell key={cell.id}>{cell.value}</TableCell>
                      ))}
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </DataTable>

          {totalItems > pageSize && (
            <div className="mt-4">
              <Pagination
                page={currentPage}
                totalItems={totalItems}
                pageSize={pageSize}
                pageSizes={[10, 20, 50]}
                onChange={({ page }) => setCurrentPage(page)}
              />
            </div>
          )}
        </div>
      </Column>

      {/* Create Notice Modal */}
      <Modal
        open={isCreateModalOpen}
        onRequestClose={() => setIsCreateModalOpen(false)}
        modalHeading="Create New Notice"
        primaryButtonText="Create"
        secondaryButtonText="Cancel"
        size="lg"
        passiveModal
      >
        <NoticeForm
          onSubmit={handleCreate}
          onCancel={() => setIsCreateModalOpen(false)}
          isLoading={createMutation.isPending}
        />
      </Modal>

      {/* Edit Notice Modal */}
      <Modal
        open={isEditModalOpen}
        onRequestClose={() => {
          setIsEditModalOpen(false)
          setSelectedNotice(null)
        }}
        modalHeading="Edit Notice"
        primaryButtonText="Update"
        secondaryButtonText="Cancel"
        size="lg"
        passiveModal
      >
        {selectedNotice && (
          <NoticeForm
            initialData={selectedNotice}
            onSubmit={handleUpdate}
            onCancel={() => {
              setIsEditModalOpen(false)
              setSelectedNotice(null)
            }}
            isLoading={updateMutation.isPending}
            isEditing
          />
        )}
      </Modal>

      {/* View Notice Modal */}
      <Modal
        open={isViewModalOpen}
        onRequestClose={() => {
          setIsViewModalOpen(false)
          setSelectedNotice(null)
        }}
        modalHeading="Notice Details"
        primaryButtonText="Close"
        size="lg"
        passiveModal
      >
        {selectedNotice && (
          <NoticeCard
            notice={selectedNotice}
            showActions
            onEdit={(notice) => {
              setSelectedNotice(notice)
              setIsViewModalOpen(false)
              setIsEditModalOpen(true)
            }}
            onToggleStatus={handleToggleStatus}
          />
        )}
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        open={!!deleteNoticeId}
        onRequestClose={() => setDeleteNoticeId(null)}
        modalHeading="Delete Notice"
        primaryButtonText="Delete"
        secondaryButtonText="Cancel"
        danger
        onRequestSubmit={() => deleteNoticeId && handleDelete(deleteNoticeId)}
      >
        <p>Are you sure you want to delete this notice? This action cannot be undone.</p>
      </Modal>
    </Grid>
  )
}
