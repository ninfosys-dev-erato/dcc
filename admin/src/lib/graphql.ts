import { GraphQLClient } from 'graphql-request'

export const graphqlClient = new GraphQLClient('/query')

export enum NoticeCategory {
  GENERAL = 'GENERAL',
  URGENT = 'URGENT',
  PUBLIC_NOTICE = 'PUBLIC_NOTICE',
  TENDER = 'TENDER',
  RECRUITMENT = 'RECRUITMENT',
  EVENT = 'EVENT',
  POLICY = 'POLICY',
  SERVICE_UPDATE = 'SERVICE_UPDATE'
}

export enum NoticePriority {
  LOW = 'LOW',
  MEDIUM = 'MEDIUM',
  HIGH = 'HIGH',
  CRITICAL = 'CRITICAL'
}

export interface Notice {
  id: string
  title: string
  content: string
  category: NoticeCategory
  priority: NoticePriority
  isActive: boolean
  publishedAt: string
  createdAt: string
  updatedAt: string
  publishedBy: string
  attachments: string[]
}

export interface NewNotice {
  title: string
  content: string
  category: NoticeCategory
  priority: NoticePriority
  publishedBy: string
  attachments?: string[]
}

export interface UpdateNotice {
  id: string
  title?: string
  content?: string
  category?: NoticeCategory
  priority?: NoticePriority
  isActive?: boolean
  attachments?: string[]
}

export interface NoticeFilter {
  category?: NoticeCategory
  priority?: NoticePriority
  isActive?: boolean
  publishedBy?: string
}

export const GET_ACTIVE_NOTICES = `
  query GetActiveNotices {
    activeNotices {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const GET_URGENT_NOTICES = `
  query GetUrgentNotices {
    urgentNotices {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const GET_NOTICES_BY_CATEGORY = `
  query GetNoticesByCategory($category: NoticeCategory!) {
    noticesByCategory(category: $category) {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const GET_NOTICES = `
  query GetNotices($filter: NoticeFilter, $limit: Int, $offset: Int) {
    notices(filter: $filter, limit: $limit, offset: $offset) {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const CREATE_NOTICE = `
  mutation CreateNotice($input: NewNotice!) {
    createNotice(input: $input) {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const UPDATE_NOTICE = `
  mutation UpdateNotice($input: UpdateNotice!) {
    updateNotice(input: $input) {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`

export const DELETE_NOTICE = `
  mutation DeleteNotice($id: ID!) {
    deleteNotice(id: $id)
  }
`

export const TOGGLE_NOTICE_STATUS = `
  mutation ToggleNoticeStatus($id: ID!) {
    toggleNoticeStatus(id: $id) {
      id
      title
      content
      category
      priority
      isActive
      publishedAt
      createdAt
      updatedAt
      publishedBy
      attachments
    }
  }
`