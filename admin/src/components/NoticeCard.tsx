import React from 'react'
import { 
  Tile, 
  Tag, 
  Button,
  StructuredListWrapper,
  StructuredListHead,
  StructuredListRow,
  StructuredListCell,
  StructuredListBody 
} from '@carbon/react'
import { 
  Calendar,
  User,
  Attachment
} from '@carbon/icons-react'
import { Notice, NoticePriority, NoticeCategory } from '../lib/graphql'

interface NoticeCardProps {
  notice: Notice
  showActions?: boolean
  onEdit?: (notice: Notice) => void
  onDelete?: (id: string) => void
  onToggleStatus?: (id: string) => void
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

const getCategoryLabel = (category: NoticeCategory) => {
  switch (category) {
    case NoticeCategory.GENERAL: return 'General'
    case NoticeCategory.URGENT: return 'Urgent'
    case NoticeCategory.PUBLIC_NOTICE: return 'Public Notice'
    case NoticeCategory.TENDER: return 'Tender'
    case NoticeCategory.RECRUITMENT: return 'Recruitment'
    case NoticeCategory.EVENT: return 'Event'
    case NoticeCategory.POLICY: return 'Policy'
    case NoticeCategory.SERVICE_UPDATE: return 'Service Update'
    default: return category
  }
}

const formatDate = (dateString: string) => {
  if (!dateString) return 'N/A'
  try {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch {
    return 'Invalid Date'
  }
}

export const NoticeCard: React.FC<NoticeCardProps> = ({ 
  notice, 
  showActions = false,
  onEdit,
  onDelete,
  onToggleStatus
}) => {
  const priorityClass = `notice-${notice.priority.toLowerCase()}`

  return (
    <Tile className={`notice-card ${priorityClass}`}>
      <div className="flex justify-between items-start mb-4">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-2">
            <Tag type={getPriorityColor(notice.priority)} size="sm">
              {notice.priority}
            </Tag>
            <Tag type="outline" size="sm">
              {getCategoryLabel(notice.category)}
            </Tag>
            {!notice.isActive && (
              <Tag type="gray" size="sm">
                Inactive
              </Tag>
            )}
          </div>
          <h3 className="text-xl font-semibold mb-2 text-gray-900">
            {notice.title}
          </h3>
        </div>
        {showActions && (
          <div className="flex gap-2">
            {onEdit && (
              <Button
                kind="ghost"
                size="sm"
                onClick={() => onEdit(notice)}
              >
                Edit
              </Button>
            )}
            {onToggleStatus && (
              <Button
                kind="ghost"
                size="sm"
                onClick={() => onToggleStatus(notice.id)}
              >
                {notice.isActive ? 'Deactivate' : 'Activate'}
              </Button>
            )}
            {onDelete && (
              <Button
                kind="danger--ghost"
                size="sm"
                onClick={() => onDelete(notice.id)}
              >
                Delete
              </Button>
            )}
          </div>
        )}
      </div>

      <div className="mb-4">
        <p className="text-gray-700 leading-relaxed">
          {notice.content}
        </p>
      </div>

      <StructuredListWrapper isCondensed>
        <StructuredListHead>
          <StructuredListRow head>
            <StructuredListCell head>Details</StructuredListCell>
            <StructuredListCell head></StructuredListCell>
          </StructuredListRow>
        </StructuredListHead>
        <StructuredListBody>
          <StructuredListRow>
            <StructuredListCell>
              <div className="flex items-center gap-2">
                <User size={16} />
                <span>Published by</span>
              </div>
            </StructuredListCell>
            <StructuredListCell>{notice.publishedBy}</StructuredListCell>
          </StructuredListRow>
          <StructuredListRow>
            <StructuredListCell>
              <div className="flex items-center gap-2">
                <Calendar size={16} />
                <span>Published on</span>
              </div>
            </StructuredListCell>
            <StructuredListCell>{formatDate(notice.publishedAt)}</StructuredListCell>
          </StructuredListRow>
          {notice.attachments && notice.attachments.length > 0 && (
            <StructuredListRow>
              <StructuredListCell>
                <div className="flex items-center gap-2">
                  <Attachment size={16} />
                  <span>Attachments</span>
                </div>
              </StructuredListCell>
              <StructuredListCell>
                <div className="flex flex-wrap gap-1">
                  {notice.attachments.map((attachment, index) => (
                    <Tag key={index} type="blue" size="sm">
                      {attachment}
                    </Tag>
                  ))}
                </div>
              </StructuredListCell>
            </StructuredListRow>
          )}
        </StructuredListBody>
      </StructuredListWrapper>
    </Tile>
  )
}