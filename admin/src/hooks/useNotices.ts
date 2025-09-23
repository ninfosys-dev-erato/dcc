import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { 
  graphqlClient, 
  GET_ACTIVE_NOTICES,
  GET_URGENT_NOTICES,
  GET_NOTICES_BY_CATEGORY,
  GET_NOTICES,
  CREATE_NOTICE,
  UPDATE_NOTICE,
  DELETE_NOTICE,
  TOGGLE_NOTICE_STATUS,
  Notice,
  NewNotice,
  UpdateNotice,
  NoticeCategory,
  NoticeFilter
} from '../lib/graphql'

export const useActiveNotices = () => {
  return useQuery<{ activeNotices: Notice[] }>({
    queryKey: ['notices', 'active'],
    queryFn: () => graphqlClient.request(GET_ACTIVE_NOTICES),
  })
}

export const useUrgentNotices = () => {
  return useQuery<{ urgentNotices: Notice[] }>({
    queryKey: ['notices', 'urgent'],
    queryFn: () => graphqlClient.request(GET_URGENT_NOTICES),
  })
}

export const useNoticesByCategory = (category: NoticeCategory) => {
  return useQuery<{ noticesByCategory: Notice[] }>({
    queryKey: ['notices', 'category', category],
    queryFn: () => graphqlClient.request(GET_NOTICES_BY_CATEGORY, { category }),
  })
}

export const useNotices = (filter?: NoticeFilter, limit?: number, offset?: number) => {
  return useQuery<{ notices: Notice[] }>({
    queryKey: ['notices', 'filtered', filter, limit, offset],
    queryFn: () => graphqlClient.request(GET_NOTICES, { filter, limit, offset }),
  })
}

export const useCreateNotice = () => {
  const queryClient = useQueryClient()
  
  return useMutation({
    mutationFn: (input: NewNotice) => 
      graphqlClient.request(CREATE_NOTICE, { input }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notices'] })
    },
  })
}

export const useUpdateNotice = () => {
  const queryClient = useQueryClient()
  
  return useMutation({
    mutationFn: (input: UpdateNotice) => 
      graphqlClient.request(UPDATE_NOTICE, { input }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notices'] })
    },
  })
}

export const useDeleteNotice = () => {
  const queryClient = useQueryClient()
  
  return useMutation({
    mutationFn: (id: string) => 
      graphqlClient.request(DELETE_NOTICE, { id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notices'] })
    },
  })
}

export const useToggleNoticeStatus = () => {
  const queryClient = useQueryClient()
  
  return useMutation({
    mutationFn: (id: string) => 
      graphqlClient.request(TOGGLE_NOTICE_STATUS, { id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notices'] })
    },
  })
}