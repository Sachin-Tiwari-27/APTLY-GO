import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { authApi, usersApi, journeysApi, nodesApi, dailyApi, assessmentsApi, gamificationApi } from "@/lib/api/client";
import { useAuthStore } from "@/lib/store/auth";
import type { Answer, LearningPrefs, Phase } from "@/lib/types";

// ── Query keys ────────────────────────────────────────────────────────────────
export const keys = {
  me:           ["me"] as const,
  journeys:     ["journeys"] as const,
  journey:      (id: string) => ["journeys", id] as const,
  journeyMap:   (id: string) => ["journeys", id, "map"] as const,
  dailyToday:   (jid: string) => ["daily", jid, "today"] as const,
  assessment:   (id: string) => ["assessment", id] as const,
  gamification: ["gamification"] as const,
  dashboard:    (jid: string) => ["dashboard", jid] as const,
};

// ── Auth ──────────────────────────────────────────────────────────────────────
export function useLogin() {
  const setAuth = useAuthStore((s) => s.setAuth);
  return useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) =>
      authApi.login(email, password),
    onSuccess: (data) => setAuth(data.user, data.token),
  });
}

export function useRegister() {
  const setAuth = useAuthStore((s) => s.setAuth);
  return useMutation({
    mutationFn: ({ email, name, password }: { email: string; name: string; password: string }) =>
      authApi.register(email, name, password),
    onSuccess: (data) => setAuth(data.user, data.token),
  });
}

// ── Users ─────────────────────────────────────────────────────────────────────
export function useMe() {
  const token = useAuthStore((s) => s.token);
  return useQuery({
    queryKey: keys.me,
    queryFn:  usersApi.me,
    enabled:  !!token,
    staleTime: 5 * 60 * 1000,
  });
}

export function useUpdatePrefs() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ prefs, markOnboarded }: { prefs: LearningPrefs; markOnboarded?: boolean }) =>
      usersApi.updatePrefs(prefs, markOnboarded),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.me }),
  });
}

// ── Journeys ──────────────────────────────────────────────────────────────────
export function useJourneys() {
  return useQuery({ queryKey: keys.journeys, queryFn: journeysApi.list });
}

export function useJourney(id: string) {
  return useQuery({
    queryKey: keys.journey(id),
    queryFn:  () => journeysApi.get(id),
    enabled:  !!id,
  });
}

export function useCreateJourney() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ goal, mode, hours_per_day, target_days }: {
      goal: string; mode: string; hours_per_day: number; target_days: number;
    }) => journeysApi.create(goal, mode, hours_per_day, target_days),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.journeys }),
  });
}

export function useConfirmPlan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, phases }: { id: string; phases: Phase[] }) =>
      journeysApi.confirmPlan(id, phases),
    onSuccess: (_, { id }) => {
      qc.invalidateQueries({ queryKey: keys.journey(id) });
      qc.invalidateQueries({ queryKey: keys.journeyMap(id) });
    },
  });
}

export function useJourneyMap(id: string) {
  return useQuery({
    queryKey: keys.journeyMap(id),
    queryFn:  () => journeysApi.getMap(id),
    enabled:  !!id,
    refetchInterval: 30_000, // live map refresh every 30s
  });
}

// ── Nodes ─────────────────────────────────────────────────────────────────────
export function useStartNode() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (nodeId: string) => nodesApi.start(nodeId),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.journeys }),
  });
}

export function useCompleteNode() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ nodeId, answers }: { nodeId: string; answers: Answer[] }) =>
      nodesApi.complete(nodeId, answers),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.journeys });
      qc.invalidateQueries({ queryKey: keys.gamification });
    },
  });
}

// ── Daily ─────────────────────────────────────────────────────────────────────
export function useTodayTask(journeyId: string) {
  return useQuery({
    queryKey: keys.dailyToday(journeyId),
    queryFn:  () => dailyApi.today(journeyId),
    enabled:  !!journeyId,
    retry:    false, // 404 = no task yet; handled in UI
  });
}

export function useGenerateDaily() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (params: {
      journey_id: string; node_id: string; node_title: string;
      difficulty: string; weak_areas?: string[];
    }) => dailyApi.generate(params.journey_id, params.node_id, params.node_title, params.difficulty, params.weak_areas),
    onSuccess: (_, vars) => qc.invalidateQueries({ queryKey: keys.dailyToday(vars.journey_id) }),
  });
}

// ── Assessments ───────────────────────────────────────────────────────────────
export function useAssessment(id: string) {
  return useQuery({
    queryKey: keys.assessment(id),
    queryFn:  () => assessmentsApi.get(id),
    enabled:  !!id,
  });
}

export function useGenerateAssessment() {
  return useMutation({
    mutationFn: (params: {
      journey_id: string; node_id: string; type: string; topic: string; difficulty: string;
    }) => assessmentsApi.generate(params.journey_id, params.node_id, params.type, params.topic, params.difficulty),
  });
}

export function useSubmitAssessment() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ assessment_id, answers }: { assessment_id: string; answers: Answer[] }) =>
      assessmentsApi.submit(assessment_id, answers),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.gamification }),
  });
}

export function useUploadAssessment() {
  return useMutation({
    mutationFn: (formData: FormData) => assessmentsApi.upload(formData),
  });
}

// ── Gamification ──────────────────────────────────────────────────────────────
export function useGamification() {
  return useQuery({
    queryKey: keys.gamification,
    queryFn:  gamificationApi.get,
    staleTime: 60_000,
  });
}

export function useDashboard(journeyId: string) {
  return useQuery({
    queryKey: keys.dashboard(journeyId),
    queryFn:  () => gamificationApi.dashboard(journeyId),
    enabled:  !!journeyId,
  });
}
