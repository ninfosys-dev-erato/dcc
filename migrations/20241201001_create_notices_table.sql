-- +goose Up
-- Create notices table for e-governance system
CREATE TABLE IF NOT EXISTS notices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('GENERAL', 'URGENT', 'PUBLIC_NOTICE', 'TENDER', 'RECRUITMENT', 'EVENT', 'POLICY', 'SERVICE_UPDATE')),
    priority TEXT NOT NULL CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    published_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    published_by TEXT NOT NULL,
    attachments TEXT[] DEFAULT '{}'
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_notices_category ON notices(category);
CREATE INDEX IF NOT EXISTS idx_notices_priority ON notices(priority);
CREATE INDEX IF NOT EXISTS idx_notices_is_active ON notices(is_active);
CREATE INDEX IF NOT EXISTS idx_notices_published_at ON notices(published_at DESC);
CREATE INDEX IF NOT EXISTS idx_notices_published_by ON notices(published_by);

-- Create a composite index for common queries
CREATE INDEX IF NOT EXISTS idx_notices_active_priority ON notices(is_active, priority) WHERE is_active = TRUE;

-- Insert sample government notices
INSERT INTO notices (title, content, category, priority, published_by, attachments) VALUES
('Digital India Initiative Launch', 
 'We are pleased to announce the launch of new digital services to make government processes more accessible to citizens. This initiative includes online passport applications, digital tax filing, and e-governance portals. Citizens can now complete many government tasks from the comfort of their homes, reducing the need for physical visits to government offices.',
 'GENERAL', 'MEDIUM', 'Digital India Team', 
 ARRAY['digital-india-brochure.pdf', 'service-list.pdf']),

('Emergency Road Closure - Main Street', 
 'URGENT: Main Street between 5th Avenue and 8th Avenue will be closed for emergency water main repairs from December 15-20, 2024. Alternative routes via Park Avenue and Central Road are recommended. Local businesses remain accessible via side streets. Emergency services have been notified of alternate routes.',
 'URGENT', 'HIGH', 'Public Works Department', 
 ARRAY['detour-map.pdf', 'traffic-advisory.pdf', 'business-access-guide.pdf']),

('Public Consultation on Environmental Protection Act 2024', 
 'The Ministry of Environment invites public comments on the proposed Environmental Protection Act 2024. This comprehensive legislation aims to strengthen environmental safeguards and promote sustainable development. Citizens can submit feedback through our online portal or attend public hearings scheduled in major cities throughout January 2025.',
 'PUBLIC_NOTICE', 'MEDIUM', 'Ministry of Environment', 
 ARRAY['draft-policy.pdf', 'consultation-schedule.pdf', 'feedback-form.pdf', 'environmental-impact-summary.pdf']),

('Government Contract Tender - IT Infrastructure Modernization', 
 'Sealed tenders are invited for the supply and installation of IT infrastructure for government offices across the state. This includes servers, networking equipment, security systems, and software licenses. Eligible vendors must have minimum 5 years experience and relevant certifications. Last date for submission: January 31, 2025.',
 'TENDER', 'HIGH', 'Procurement Department', 
 ARRAY['tender-document.pdf', 'technical-specifications.pdf', 'terms-conditions.pdf', 'vendor-qualification-criteria.pdf']),

('Government Job Openings - Multiple Departments', 
 'Applications are invited for various positions including Administrative Officers (Grade II), IT Specialists, Public Relations Officers, and Field Inspectors. This recruitment drive aims to fill 200+ positions across different departments. Online applications must be submitted through the official recruitment portal by January 15, 2025.',
 'RECRUITMENT', 'HIGH', 'Human Resources Department', 
 ARRAY['job-descriptions.pdf', 'application-form.pdf', 'eligibility-criteria.pdf', 'exam-syllabus.pdf']),

('Republic Day Celebration 2025', 
 'Join us for the Republic Day celebration at Central Park on January 26, 2025. The event features cultural programs, food stalls, children''s activities, and a spectacular fireworks display. Entry is free for all citizens. The celebration starts at 9:00 AM with flag hoisting ceremony followed by cultural performances.',
 'EVENT', 'LOW', 'Cultural Affairs Department', 
 ARRAY['event-schedule.pdf', 'venue-map.pdf', 'parking-information.pdf']),

('New Healthcare Policy Implementation - Universal Coverage', 
 'The updated healthcare policy will be implemented from January 1, 2025. This landmark policy includes expanded coverage for all citizens, reduced co-payments, additional preventive care benefits, and coverage for mental health services. All existing health cards will be automatically upgraded with new benefits.',
 'POLICY', 'CRITICAL', 'Health Ministry', 
 ARRAY['policy-summary.pdf', 'coverage-details.pdf', 'implementation-guide.pdf', 'benefits-comparison.pdf']),

('Online Tax Filing System Scheduled Maintenance', 
 'The online tax filing system will undergo scheduled maintenance from December 25-27, 2024, 11:00 PM to 6:00 AM daily. During this period, the system will be unavailable for filing returns and making payments. Citizens are advised to plan their submissions accordingly. Emergency contact support will be available.',
 'SERVICE_UPDATE', 'MEDIUM', 'Tax Department', 
 ARRAY['maintenance-schedule.pdf', 'alternative-filing-options.pdf']),

('New Water Conservation Measures', 
 'Due to the ongoing drought conditions, new water conservation measures will be implemented starting February 1, 2025. These include restricted watering hours, mandatory low-flow fixtures for new constructions, and incentives for rainwater harvesting systems. Violations may result in penalties.',
 'POLICY', 'HIGH', 'Water Resources Department', 
 ARRAY['conservation-guidelines.pdf', 'penalty-structure.pdf', 'incentive-programs.pdf']),

('Public Transport Route Changes', 
 'Several bus routes will be modified starting January 10, 2025, to improve connectivity to the new commercial district. Routes 15, 23, and 47 will have extended schedules, while new express routes 101 and 102 will connect suburban areas directly to the city center.',
 'SERVICE_UPDATE', 'MEDIUM', 'Transportation Authority', 
 ARRAY['new-route-map.pdf', 'schedule-changes.pdf', 'fare-information.pdf']),

('Citizen Feedback Survey 2025', 
 'Your opinion matters! Participate in our annual citizen satisfaction survey to help improve government services. The survey covers various aspects including public transportation, healthcare, education, and digital services. All responses are anonymous and will directly influence policy decisions.',
 'GENERAL', 'LOW', 'Citizen Services Department', 
 ARRAY['survey-link-qr.pdf', 'privacy-notice.pdf']),

('Emergency Contact System Upgrade', 
 'The city''s emergency contact system (911) will undergo a major upgrade from January 15-17, 2025. During this period, backup systems will be operational, but response times may be slightly longer. Citizens are encouraged to use alternative emergency contacts provided for each service area.',
 'URGENT', 'CRITICAL', 'Emergency Services', 
 ARRAY['backup-contacts.pdf', 'emergency-procedures.pdf']);

-- Update timestamps to show variety
UPDATE notices SET published_at = NOW() - INTERVAL '1 days' WHERE category = 'URGENT';
UPDATE notices SET published_at = NOW() - INTERVAL '3 days' WHERE category = 'TENDER';
UPDATE notices SET published_at = NOW() - INTERVAL '7 days' WHERE category = 'RECRUITMENT';
UPDATE notices SET published_at = NOW() - INTERVAL '2 days' WHERE category = 'EVENT';
UPDATE notices SET published_at = NOW() - INTERVAL '5 days' WHERE priority = 'CRITICAL';

-- Create some inactive notices for testing
UPDATE notices SET is_active = FALSE WHERE title LIKE '%Maintenance%' AND RANDOM() < 0.3;

-- +goose Down
DROP TABLE IF EXISTS notices;