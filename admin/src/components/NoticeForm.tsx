import React, { useState } from 'react'
import {
  Form,
  TextInput,
  TextArea,
  Select,
  SelectItem,
  Button,
  Grid,
  Column,
  Tag,
  ButtonSet,
  InlineNotification
} from '@carbon/react'
import { Add } from '@carbon/icons-react'
import { NewNotice, UpdateNotice, NoticeCategory, NoticePriority } from '../lib/graphql'

interface NoticeFormProps {
  initialData?: Partial<UpdateNotice>
  onSubmit: (data: NewNotice | UpdateNotice) => Promise<void>
  onCancel?: () => void
  isLoading?: boolean
  isEditing?: boolean
}

type NoticeFormState = {
  title: string
  content: string
  category: NoticeCategory
  priority: NoticePriority
  publishedBy: string
  attachments: string[]
}

export const NoticeForm: React.FC<NoticeFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
  isLoading = false,
  isEditing = false
}) => {
  const [formData, setFormData] = useState<NoticeFormState>({
    title: initialData?.title || '',
    content: initialData?.content || '',
    category: initialData?.category || NoticeCategory.GENERAL,
    priority: initialData?.priority || NoticePriority.MEDIUM,
    publishedBy: 'Admin', // Could be dynamic based on authenticated user
    attachments: initialData?.attachments || []
  })

  const [newAttachment, setNewAttachment] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})

  const validateForm = () => {
    const newErrors: Record<string, string> = {}

    if (!formData.title.trim()) {
      newErrors.title = 'Title is required'
    }

    if (!formData.content.trim()) {
      newErrors.content = 'Content is required'
    }

    if (formData.title.length > 200) {
      newErrors.title = 'Title must be less than 200 characters'
    }

    if (formData.content.length > 5000) {
      newErrors.content = 'Content must be less than 5000 characters'
    }

    setErrors(newErrors)
    return Object.keys(newErrors).length === 0
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    
    if (!validateForm()) {
      return
    }

    if (isEditing && initialData?.id) {
      const { title, content, category, priority, attachments } = formData
      const updatePayload: UpdateNotice = {
        id: initialData.id,
        title,
        content,
        category,
        priority,
        attachments,
      }
      await onSubmit(updatePayload)
    } else {
      const { title, content, category, priority, publishedBy, attachments } = formData
      const createPayload: NewNotice = {
        title,
        content,
        category,
        priority,
        publishedBy,
        attachments,
      }
      await onSubmit(createPayload)
    }
  }

  const addAttachment = () => {
    if (newAttachment.trim() && !formData.attachments.includes(newAttachment.trim())) {
      setFormData(prev => ({
        ...prev,
        attachments: [...prev.attachments, newAttachment.trim()]
      }))
      setNewAttachment('')
    }
  }

  const removeAttachment = (index: number) => {
    setFormData(prev => ({
      ...prev,
      attachments: prev.attachments.filter((_, i) => i !== index)
    }))
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && e.target === e.currentTarget) {
      e.preventDefault()
      addAttachment()
    }
  }

  return (
    <Form onSubmit={handleSubmit}>
      <Grid>
        <Column lg={16} md={8} sm={4}>
          <TextInput
            id="title"
            labelText="Notice Title *"
            value={formData.title}
            onChange={(e) => setFormData(prev => ({ ...prev, title: e.target.value }))}
            invalid={!!errors.title}
            invalidText={errors.title}
            placeholder="Enter notice title..."
          />
        </Column>

        <Column lg={8} md={4} sm={4}>
          <Select
            id="category"
            labelText="Category *"
            value={formData.category}
            onChange={(e) => setFormData(prev => ({ ...prev, category: e.target.value as NoticeCategory }))}
          >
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
            id="priority"
            labelText="Priority *"
            value={formData.priority}
            onChange={(e) => setFormData(prev => ({ ...prev, priority: e.target.value as NoticePriority }))}
          >
            <SelectItem value={NoticePriority.LOW} text="Low" />
            <SelectItem value={NoticePriority.MEDIUM} text="Medium" />
            <SelectItem value={NoticePriority.HIGH} text="High" />
            <SelectItem value={NoticePriority.CRITICAL} text="Critical" />
          </Select>
        </Column>

        <Column lg={16} md={8} sm={4}>
          <TextArea
            id="content"
            labelText="Notice Content *"
            value={formData.content}
            onChange={(e) => setFormData(prev => ({ ...prev, content: e.target.value }))}
            invalid={!!errors.content}
            invalidText={errors.content}
            placeholder="Enter the full content of the notice..."
            rows={8}
          />
        </Column>

        <Column lg={16} md={8} sm={4}>
          <div className="mb-4">
            <label className="cds--label">Attachments</label>
            <div className="flex gap-2 mt-2">
              <TextInput
                id="new-attachment"
                labelText=""
                value={newAttachment}
                onChange={(e) => setNewAttachment(e.target.value)}
                onKeyPress={handleKeyPress}
                placeholder="Enter attachment name or URL..."
                className="flex-1"
              />
              <Button
                kind="secondary"
                size="md"
                onClick={addAttachment}
                renderIcon={Add}
                disabled={!newAttachment.trim()}
              >
                Add
              </Button>
            </div>
            
            {formData.attachments.length > 0 && (
              <div className="mt-3 flex flex-wrap gap-2">
                {formData.attachments.map((attachment, index) => (
                  <Tag
                    key={index}
                    type="blue"
                    filter
                    onClose={() => removeAttachment(index)}
                  >
                    {attachment}
                  </Tag>
                ))}
              </div>
            )}
          </div>
        </Column>

        {Object.keys(errors).length > 0 && (
          <Column lg={16} md={8} sm={4}>
            <InlineNotification
              kind="error"
              title="Please fix the following errors:"
              subtitle={Object.values(errors).join(', ')}
              lowContrast
            />
          </Column>
        )}

        <Column lg={16} md={8} sm={4}>
          <ButtonSet>
            <Button
              kind="secondary"
              onClick={onCancel}
              disabled={isLoading}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              disabled={isLoading}
            >
              {isLoading ? 'Saving...' : (isEditing ? 'Update Notice' : 'Create Notice')}
            </Button>
          </ButtonSet>
        </Column>
      </Grid>
    </Form>
  )
}
