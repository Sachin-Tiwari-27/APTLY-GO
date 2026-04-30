// ── Auth ──────────────────────────────────────────────────────────────────────
export interface LearningPrefs {
  style: "visual" | "reading" | "hands_on";
  format: "short" | "long";
  daily_hours: number;
  timezone: string;
  skill_level: "beginner" | "intermediate" | "advanced";
}

export interface User {
  id: string;
  email: string;
  name: string;
  learning_prefs: LearningPrefs;
  onboarding_done: boolean;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  user: User;
  token: string;
}

// ── Journey ───────────────────────────────────────────────────────────────────
export type JourneyMode   = "custom" | "teach_me";
export type JourneyStatus = "draft" | "active" | "paused" | "completed";
export type JourneyTheme  = "rainforest" | "desert" | "ice_mountain" | "space";

export interface Topic {
  topic_id: string;
  title: string;
  difficulty: "easy" | "medium" | "hard";
  type: "topic" | "assessment" | "milestone";
  estimated_minutes: number;
  prerequisites: string[];
}

export interface Phase {
  phase_id: string;
  title: string;
  duration_days: number;
  topics: Topic[];
}

export interface JourneyPlan {
  phases: Phase[];
  total_days: number;
  daily_commitment_minutes: number;
}

export interface Journey {
  id: string;
  user_id: string;
  title: string;
  goal: string;
  mode: JourneyMode;
  status: JourneyStatus;
  theme: JourneyTheme;
  plan?: JourneyPlan;
  created_at: string;
  updated_at: string;
}

// ── Node ─────────────────────────────────────────────────────────────────────
export type NodeType   = "topic" | "assessment" | "milestone" | "event" | "boss";
export type NodeStatus = "locked" | "available" | "in_progress" | "completed" | "failed" | "skipped";

export interface NodeRewards {
  xp: number;
  coins: number;
}

export interface MapNode {
  id: string;
  journey_id: string;
  type: NodeType;
  title: string;
  status: NodeStatus;
  difficulty: "easy" | "medium" | "hard";
  position_x: number;
  position_y: number;
  phase_id: string;
  prerequisites: string[];
  rewards: NodeRewards;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface MapEdge {
  from: string;
  to: string;
  type: "default" | "reinforcement" | "challenge";
}

export interface JourneyMap {
  journey_id: string;
  nodes: MapNode[];
  edges: MapEdge[];
  active_node_id: string | null;
}

// ── Daily Task ────────────────────────────────────────────────────────────────
export interface Lesson {
  summary: string;
  key_concepts: string[];
  explanation: string;
  examples: string[];
}

export interface Practice {
  prompt: string;
  hints: string[];
}

export interface DailyTasks {
  lesson: Lesson;
  practice: Practice;
}

export type DailyTaskStatus = "pending" | "in_progress" | "completed" | "skipped";

export interface DailyTask {
  id: string;
  journey_id: string;
  node_id: string;
  scheduled_date: string;
  tasks: DailyTasks;
  status: DailyTaskStatus;
  completed_at?: string;
}

// ── Assessment ────────────────────────────────────────────────────────────────
export type AssessmentType = "daily" | "recall" | "weekly" | "monthly" | "surprise" | "custom";

export interface Question {
  id: string;
  type: "multiple_choice" | "short_answer" | "fill_blank";
  text: string;
  options?: string[];
  rubric?: string;
}

export interface Answer {
  question_id: string;
  value: string;
}

export interface AssessmentFeedback {
  score: number;
  pass: boolean;
  strengths: string[];
  weaknesses: string[];
  recommendations: string[];
  corrected_answer?: string;
}

export interface Assessment {
  id: string;
  journey_id: string;
  node_id: string;
  type: AssessmentType;
  questions: Question[];
  user_answers?: Answer[];
  score?: number;
  ai_feedback?: AssessmentFeedback;
  attempt_count: number;
  submitted_at?: string;
  created_at: string;
}

// ── Gamification ──────────────────────────────────────────────────────────────
export interface Avatar {
  vehicle: "tier_1" | "tier_2" | "tier_3" | "tier_4";
  skin: string;
  accessories: string[];
}

export interface UserGamification {
  id: string;
  user_id: string;
  xp_total: number;
  level: number;
  streak_days: number;
  longest_streak: number;
  coins: number;
  avatar: Avatar;
  last_activity_at?: string;
  updated_at: string;
}

export interface GamificationEvent {
  type: "trophy" | "storm" | "mystery_box" | "boss" | "streak_fire";
  payload: Record<string, unknown>;
}

// ── Dashboard ─────────────────────────────────────────────────────────────────
export interface Dashboard {
  progress_pct: number;
  streak: number;
  xp: number;
  level: number;
  skill_gaps: string[];
  score_trend: number[];
}

// ── Start / Complete ──────────────────────────────────────────────────────────
export interface NodeStartResult {
  lesson: Lesson;
  practice: Practice;
  assessment_config: Record<string, unknown>;
  node: MapNode;
}

export interface NodeCompleteResult {
  score: number;
  feedback?: AssessmentFeedback;
  xp_earned: number;
  next_node_id?: string;
  adapt_action: "REINFORCE" | "ACCELERATE" | "CONTINUE";
}

// ── API error ─────────────────────────────────────────────────────────────────
export interface APIError {
  type: string;
  title: string;
  status: number;
  detail: string;
}
