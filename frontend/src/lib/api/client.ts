import axios, { AxiosError, AxiosInstance } from "axios";
import type {
  AuthResponse, User, LearningPrefs, Journey, JourneyPlan, JourneyMap,
  DailyTask, Assessment, Answer, AssessmentFeedback, UserGamification,
  Dashboard, NodeStartResult, NodeCompleteResult, Phase, APIError,
} from "@/lib/types";

// ── Base client ───────────────────────────────────────────────────────────────

const createClient = (): AxiosInstance => {
  const client = axios.create({
    baseURL: process.env.NEXT_PUBLIC_API_URL ?? "",
    timeout: 30_000,
    headers: { "Content-Type": "application/json" },
  });

  // Attach JWT from localStorage
  client.interceptors.request.use((config) => {
    if (typeof window !== "undefined") {
      const token = localStorage.getItem("aptlygo_token");
      if (token) config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  });

  // Normalise errors to APIError shape
  client.interceptors.response.use(
    (res) => res,
    (err: AxiosError<APIError>) => {
      if (err.response?.status === 401 && typeof window !== "undefined") {
        localStorage.removeItem("aptlygo_token");
        window.location.href = "/login";
      }
      return Promise.reject(err);
    }
  );

  return client;
};

export const api = createClient();

// ── Auth ──────────────────────────────────────────────────────────────────────

export const authApi = {
  register: (email: string, name: string, password: string) =>
    api.post<AuthResponse>("/api/v1/auth/register", { email, name, password }).then((r) => r.data),

  login: (email: string, password: string) =>
    api.post<AuthResponse>("/api/v1/auth/login", { email, password }).then((r) => r.data),
};

// ── Users ─────────────────────────────────────────────────────────────────────

export const usersApi = {
  me: () => api.get<User>("/api/v1/users/me").then((r) => r.data),

  updatePrefs: (prefs: LearningPrefs, markOnboarded = false) =>
    api.put<{ status: string }>("/api/v1/users/me/preferences", {
      prefs, mark_onboarded: markOnboarded,
    }).then((r) => r.data),
};

// ── Journeys ──────────────────────────────────────────────────────────────────

export const journeysApi = {
  create: (goal: string, mode: string, hours_per_day: number, target_days: number) =>
    api.post<{ journey_id: string; journey: Journey; plan: JourneyPlan; status: string }>(
      "/api/v1/journeys", { goal, mode, hours_per_day, target_days }
    ).then((r) => r.data),

  list: () => api.get<Journey[]>("/api/v1/journeys").then((r) => r.data),

  get: (id: string) => api.get<Journey>(`/api/v1/journeys/${id}`).then((r) => r.data),

  confirmPlan: (id: string, phases: Phase[]) =>
    api.put<{ journey_id: string; status: string; nodes_created: number }>(
      `/api/v1/journeys/${id}/plan`, { phases }
    ).then((r) => r.data),

  getMap: (id: string) =>
    api.get<JourneyMap>(`/api/v1/journeys/${id}/map`).then((r) => r.data),
};

// ── Nodes ─────────────────────────────────────────────────────────────────────

export const nodesApi = {
  start: (id: string) =>
    api.post<NodeStartResult>(`/api/v1/nodes/${id}/start`).then((r) => r.data),

  complete: (id: string, answers: Answer[]) =>
    api.post<NodeCompleteResult>(`/api/v1/nodes/${id}/complete`, { answers }).then((r) => r.data),

  fail: (id: string, reason: string) =>
    api.post<{ status: string; reinforcement_node: unknown }>(
      `/api/v1/nodes/${id}/fail`, { reason }
    ).then((r) => r.data),
};

// ── Daily ─────────────────────────────────────────────────────────────────────

export const dailyApi = {
  generate: (journey_id: string, node_id: string, node_title: string, difficulty: string, weak_areas: string[] = []) =>
    api.post<DailyTask>("/api/v1/daily/generate", {
      journey_id, node_id, node_title, difficulty, weak_areas,
    }).then((r) => r.data),

  today: (journeyId: string) =>
    api.get<DailyTask>(`/api/v1/daily/${journeyId}/today`).then((r) => r.data),

  complete: (id: string) =>
    api.post<{ status: string }>(`/api/v1/daily/${id}/complete`).then((r) => r.data),
};

// ── Assessments ───────────────────────────────────────────────────────────────

export const assessmentsApi = {
  generate: (journey_id: string, node_id: string, type: string, topic: string, difficulty: string) =>
    api.post<Assessment>("/api/v1/assessments/generate", {
      journey_id, node_id, type, topic, difficulty,
    }).then((r) => r.data),

  get: (id: string) =>
    api.get<Assessment>(`/api/v1/assessments/${id}`).then((r) => r.data),

  submit: (assessment_id: string, answers: Answer[]) =>
    api.post<AssessmentFeedback>("/api/v1/assessments/submit", {
      assessment_id, answers,
    }).then((r) => r.data),

  upload: (formData: FormData) =>
    api.post<AssessmentFeedback>("/api/v1/assessments/upload", formData, {
      headers: { "Content-Type": "multipart/form-data" },
    }).then((r) => r.data),
};

// ── Gamification ──────────────────────────────────────────────────────────────

export const gamificationApi = {
  get: () =>
    api.get<UserGamification>("/api/v1/users/me/gamification").then((r) => r.data),

  dashboard: (journey_id: string) =>
    api.get<Dashboard>("/api/v1/users/me/dashboard", { params: { journey_id } }).then((r) => r.data),
};
