import { useState, useEffect, useMemo, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useProjectStore } from '@/stores/projectStore'
import {
  useProjectFindings,
  useRunProjectWorkflow,
  useStopProjectWorkflow,
  useRetryFailedProjectAgent,
  useTakeControlProject,
  useResumeSessionProject,
  useDeleteProjectWorkflowInstance,
  useSetStopEndlessLoopAfterIteration,
  useContinueProjectWorkflow,
  useFailProjectWorkflow,
} from '@/hooks/useTickets'
import { useProjectWorkflowWindow, useProjectInstanceDetail, withFindings, EMPTY_SESSIONS } from '@/hooks/useProjectWorkflowQueries'
import { listWorkflowDefs } from '@/api/workflows'
import { cancelUpload } from '@/api/artifacts'
import { WorkflowTabContent } from './WorkflowTabContent'
import { RunWorkflowForm } from './RunWorkflowForm'
import { InstanceList, ProjectWorkflowTabBar } from './ProjectWorkflowComponents'
import { partitionWorkflowInstances } from '@/lib/utils'
import type { InputArtifactRef } from '@/types/artifact'
import type { ProjectWorkflowTabId, StartMode } from './ProjectWorkflowComponents'
import { ProjectFindingsTab } from '@/components/workflow/ProjectFindingsTab'
import { ProjectTerminalTab } from './ProjectTerminalTab'
import { ProjectTraceSection } from './ProjectTraceSection'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Repeat, ChartGantt } from 'lucide-react'
import { LaunchObserverButton } from '@/components/observer/LaunchObserverButton'
import type { SelectedAgentData } from '@/components/workflow/PhaseGraph/types'
import { useInteractiveSessionsStore } from '@/stores/interactiveSessionsStore'

type TabId = ProjectWorkflowTabId

export function ProjectWorkflowsPage() {
  const currentProject = useProjectStore((s) => s.currentProject)
  const projectsLoaded = useProjectStore((s) => s.projectsLoaded)

  const [activeTab, setActiveTab] = useState<TabId>('run')
  const [selectedInstanceId, setSelectedInstanceId] = useState('')
  const [logPanelCollapsed, setLogPanelCollapsed] = useState(false)
  const [selectedPanelAgent, setSelectedPanelAgent] = useState<SelectedAgentData | null>(null)
  const [deleteTargetId, setDeleteTargetId] = useState<string | null>(null)
  const [traceInstanceId, setTraceInstanceId] = useState<string | null>(null)

  // Run Workflow form state
  const [selectedWorkflowDef, setSelectedWorkflowDef] = useState('')
  const [instructions, setInstructions] = useState('')
  const [stagedArtifacts, setStagedArtifacts] = useState<InputArtifactRef[]>([])
  const [hasUploadPending, setHasUploadPending] = useState(false)
  const launchedRef = useRef(false)

  const addSession = useInteractiveSessionsStore((s) => s.add)

  // WebSocket subscription is handled by WebSocketProvider (project-wide)

  const { allWorkflows, hasMoreHistory, loadOlder, loadingOlder } = useProjectWorkflowWindow(currentProject)

  const { data: projectFindings } = useProjectFindings(currentProject)

  const { data: workflowDefs, isLoading: defsLoading } = useQuery({
    queryKey: ['workflows', 'defs', currentProject],
    queryFn: listWorkflowDefs,
    enabled: projectsLoaded,
  })

  const runMutation = useRunProjectWorkflow()
  const stopMutation = useStopProjectWorkflow()
  const retryFailedMutation = useRetryFailedProjectAgent()
  const takeControlMutation = useTakeControlProject()
  const resumeSessionMutation = useResumeSessionProject()
  const deleteMutation = useDeleteProjectWorkflowInstance()
  const stopEndlessLoopMutation = useSetStopEndlessLoopAfterIteration()
  const continueMutation = useContinueProjectWorkflow()
  const failMutation = useFailProjectWorkflow()

  // Filter to project-scoped workflows only
  const projectWorkflows = workflowDefs
    ? Object.entries(workflowDefs).filter(([_id, def]) => def.scope_type === 'project')
    : []

  // Auto-select first workflow def
  useEffect(() => {
    if (projectWorkflows.length > 0 && !selectedWorkflowDef) {
      setSelectedWorkflowDef(projectWorkflows[0][0])
    }
  }, [projectWorkflows, selectedWorkflowDef])

  const { runningInstances, failedInstances, completedInstances } = useMemo(
    () => partitionWorkflowInstances(allWorkflows),
    [allWorkflows]
  )

  const tabInstances = activeTab === 'running' ? runningInstances
    : activeTab === 'failed' ? failedInstances
    : completedInstances
  const instanceIds = Object.keys(tabInstances)
  // Completed sorts by completion time, Failed by creation time — both newest-first.
  const sortKey = activeTab === 'completed' ? 'completed_at' : activeTab === 'failed' ? 'initialized_at' : null
  if (sortKey) {
    instanceIds.sort((a, b) => (tabInstances[b]?.[sortKey] ?? '').localeCompare(tabInstances[a]?.[sortKey] ?? ''))
  }
  const hasWorkflow = instanceIds.length > 0
  const hasMultipleWorkflows = instanceIds.length > 1

  const defaultState = instanceIds.length > 0 ? tabInstances[instanceIds[0]] : null
  const resolvedInstanceId = (selectedInstanceId && tabInstances[selectedInstanceId])
    ? selectedInstanceId
    : instanceIds[0] || ''
  const listState = (selectedInstanceId && tabInstances[selectedInstanceId])
    ? tabInstances[selectedInstanceId]
    : defaultState
  const detail = useProjectInstanceDetail(currentProject, resolvedInstanceId || null)
  const traceDetail = useProjectInstanceDetail(currentProject, traceInstanceId)
  const displayedState = useMemo(
    () => withFindings(listState, detail.findings, detail.workflowFindings),
    [listState, detail.findings, detail.workflowFindings]
  )
  const traceState = useMemo(
    () => withFindings(traceInstanceId ? allWorkflows[traceInstanceId] : null, traceDetail.findings, traceDetail.workflowFindings),
    [allWorkflows, traceInstanceId, traceDetail.findings, traceDetail.workflowFindings]
  )
  const sessions = detail.sessions ?? EMPTY_SESSIONS

  // Build display labels: "workflow-name (#short-id)"
  const { selectorLabels, displayedWorkflowName } = useMemo(() => {
    const labels: Record<string, string> = {}
    for (const id of instanceIds) {
      const name = tabInstances[id]?.workflow ?? id
      const shortId = id.substring(0, 8)
      labels[id] = `${name} (#${shortId})`
    }
    return {
      selectorLabels: labels,
      displayedWorkflowName: labels[resolvedInstanceId] ?? '',
    }
  }, [instanceIds, tabInstances, resolvedInstanceId])

  const activeAgents = displayedState?.active_agents ?? {}

  const orchestrationStatus = displayedState?.findings?.['_orchestration'] as
    | { status?: string }
    | undefined
  const isOrchestrated = orchestrationStatus?.status === 'running'

  const hasActivePhase = displayedState?.phases
    ? Object.values(displayedState.phases).some((p) => p.status === 'in_progress')
    : false

  const runningCount = Object.keys(runningInstances).length
  const failedCount = Object.keys(failedInstances).length
  const completedCount = Object.keys(completedInstances).length

  const handleTabSwitch = (tab: TabId) => {
    setActiveTab(tab)
    setSelectedInstanceId('')
    setSelectedPanelAgent(null)
    setTraceInstanceId(null)
  }

  const handleResumeSession = (sessionId: string) => {
    if (!currentProject) return
    resumeSessionMutation.mutate(
      { projectId: currentProject, params: { session_id: sessionId } },
      { onSuccess: (data) => pushToStore(data.session_id, 'agent') }
    )
  }

  const pushToStore = (sessionId: string, agentType: string, instanceId?: string) => {
    if (!currentProject) return
    addSession({
      sessionId,
      agentType,
      scope: { type: 'project', projectId: currentProject },
      workflow: displayedState?.workflow ?? selectedWorkflowDef,
      instanceId: (instanceId ?? resolvedInstanceId) || undefined,
      startedAt: Date.now(),
    })
  }

  const handleRun = async (startMode: StartMode = 'normal') => {
    if (!selectedWorkflowDef || !currentProject) return
    try {
      const result = await runMutation.mutateAsync({
        projectId: currentProject,
        params: {
          workflow: selectedWorkflowDef,
          ...(startMode !== 'endless' && instructions ? { instructions } : {}),
          ...(startMode === 'interactive' && { interactive: true }),
          ...(startMode === 'plan' && { plan_mode: true }),
          ...(startMode === 'endless' && { endless_loop: true }),
          ...(stagedArtifacts.length > 0 && { input_artifacts: stagedArtifacts }),
        },
      })

      if ((startMode === 'interactive' || startMode === 'plan') && result.session_id) {
        pushToStore(
          result.session_id,
          startMode === 'plan' ? 'planner' : selectedWorkflowDef,
          result.instance_id,
        )
      }

      launchedRef.current = true
      setInstructions('')
      setStagedArtifacts([])
      setHasUploadPending(false)
      setSelectedInstanceId(result.instance_id)
      setActiveTab('running')
    } catch {
      // Error handled by mutation state
    }
  }

  // Cancel staged uploads when leaving the run tab without submitting
  useEffect(() => {
    if (activeTab !== 'run' && !launchedRef.current && stagedArtifacts.length > 0) {
      stagedArtifacts.forEach(a => cancelUpload(a.upload_id).catch(() => {}))
      setStagedArtifacts([])
      setHasUploadPending(false)
      launchedRef.current = false
    }
  }, [activeTab]) // eslint-disable-line react-hooks/exhaustive-deps

  // Cancel staged uploads on page unmount
  useEffect(() => {
    return () => {
      if (!launchedRef.current) {
        stagedArtifacts.forEach(a => cancelUpload(a.upload_id).catch(() => {}))
      }
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="max-w-full px-4 space-y-6">
      <div>
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold">Project Workflows</h1>
          <LaunchObserverButton payload={{ scope: 'project', project_id: currentProject }} />
        </div>
        <p className="text-sm text-muted-foreground mt-1">
          Workflows that run at project level without a ticket. Typically used for ticket management and project-wide tasks. Changes are made directly in the project root (no worktree or auto-merge).
        </p>
      </div>

      <ProjectWorkflowTabBar
        activeTab={activeTab}
        onTabSwitch={handleTabSwitch}
        runningCount={runningCount}
        failedCount={failedCount}
        completedCount={completedCount}
        moreHistory={hasMoreHistory}
      />

      {activeTab === 'run' && (
        <RunWorkflowForm
          projectWorkflows={projectWorkflows}
          defsLoading={defsLoading}
          selectedWorkflowDef={selectedWorkflowDef}
          onSelectWorkflowDef={setSelectedWorkflowDef}
          instructions={instructions}
          onInstructionsChange={setInstructions}
          onRun={handleRun}
          runPending={runMutation.isPending}
          runError={runMutation.isError ? runMutation.error : null}
          onStagedArtifactsChange={setStagedArtifacts}
          hasUploadPending={hasUploadPending}
          onUploadPendingChange={setHasUploadPending}
          projectId={currentProject}
          onDynamicRunSuccess={(id) => { setSelectedInstanceId(id); setActiveTab('running') }}
        />
      )}

      {activeTab === 'findings' && currentProject && (
        <ProjectFindingsTab projectId={currentProject} />
      )}

      {traceInstanceId && (
        <ProjectTraceSection
          instanceId={traceInstanceId}
          workflowState={traceState ?? undefined}
          sessions={traceDetail.sessions ?? EMPTY_SESSIONS}
          selectedPanelAgent={selectedPanelAgent}
          onAgentSelect={setSelectedPanelAgent}
          logPanelCollapsed={logPanelCollapsed}
          onClose={() => setTraceInstanceId(null)}
          onResumeSession={handleResumeSession}
          resumePending={resumeSessionMutation.isPending}
          projectFindings={projectFindings}
        />
      )}

      {activeTab === 'completed' && !traceInstanceId && (
        <ProjectTerminalTab
          instanceIds={instanceIds}
          instances={tabInstances}
          resolvedInstanceId={resolvedInstanceId}
          selectedInstanceId={selectedInstanceId}
          onSelectInstance={setSelectedInstanceId}
          onDelete={setDeleteTargetId}
          onTrace={setTraceInstanceId}
          displayedState={displayedState}
          displayedWorkflowName={displayedWorkflowName}
          selectorLabels={selectorLabels}
          sessions={sessions}
          logPanelCollapsed={logPanelCollapsed}
          onToggleLogPanel={() => setLogPanelCollapsed((p) => !p)}
          selectedPanelAgent={selectedPanelAgent}
          onAgentSelect={setSelectedPanelAgent}
          onResumeSession={handleResumeSession}
          resumePending={resumeSessionMutation.isPending}
          projectFindings={projectFindings}
          hasMoreHistory={hasMoreHistory}
          onLoadOlder={loadOlder}
          loadingOlder={loadingOlder}
          headerExtra={
            <LaunchObserverButton
              payload={{ scope: 'workflow', project_id: currentProject, workflow_id: displayedState?.workflow ?? displayedWorkflowName }}
            />
          }
        />
      )}

      {activeTab === 'failed' && !traceInstanceId && (
        <ProjectTerminalTab
          instanceIds={instanceIds}
          instances={tabInstances}
          resolvedInstanceId={resolvedInstanceId}
          selectedInstanceId={selectedInstanceId}
          onSelectInstance={setSelectedInstanceId}
          onDelete={setDeleteTargetId}
          onTrace={setTraceInstanceId}
          displayedState={displayedState}
          displayedWorkflowName={displayedWorkflowName}
          selectorLabels={selectorLabels}
          sessions={sessions}
          logPanelCollapsed={logPanelCollapsed}
          onToggleLogPanel={() => setLogPanelCollapsed((p) => !p)}
          selectedPanelAgent={selectedPanelAgent}
          onAgentSelect={setSelectedPanelAgent}
          onResumeSession={handleResumeSession}
          resumePending={resumeSessionMutation.isPending}
          projectFindings={projectFindings}
          hasMoreHistory={hasMoreHistory}
          onLoadOlder={loadOlder}
          loadingOlder={loadingOlder}
          onRetryFailed={(sessionId) =>
            currentProject &&
            retryFailedMutation.mutate({
              projectId: currentProject,
              params: {
                workflow: displayedState?.workflow ?? '',
                session_id: sessionId,
                instance_id: resolvedInstanceId || undefined,
              },
            })
          }
          retryingSessionId={
            retryFailedMutation.isPending
              ? (retryFailedMutation.variables?.params.session_id ?? null)
              : null
          }
        />
      )}

      {activeTab === 'running' && !traceInstanceId && (
        <>
          {instanceIds.length > 0 && (
            <div className="flex items-start gap-2">
              <div className="flex-1 min-w-0">
                <InstanceList
                  instanceIds={instanceIds}
                  instances={tabInstances}
                  labels={selectorLabels}
                  selectedId={resolvedInstanceId}
                  onSelect={setSelectedInstanceId}
                  tab={activeTab}
                />
              </div>
              {resolvedInstanceId && (
                <Button variant="outline" size="sm" onClick={() => setTraceInstanceId(resolvedInstanceId)}>
                  <ChartGantt className="h-3.5 w-3.5 mr-1" />
                  Trace
                </Button>
              )}
            </div>
          )}
          {displayedState?.endless_loop === true && displayedState?.status === 'active' && resolvedInstanceId && (
            <div className="flex flex-wrap items-center gap-4 rounded-md border border-border bg-muted/30 px-3 py-2 text-sm">
              <Badge variant="secondary" className="flex items-center gap-1">
                <Repeat className="h-3.5 w-3.5" />
                Endless loop
              </Badge>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={displayedState?.stop_endless_loop_after_iteration === true}
                  onChange={(e) =>
                    currentProject &&
                    stopEndlessLoopMutation.mutate({
                      projectId: currentProject,
                      instanceId: resolvedInstanceId,
                      stop: e.target.checked,
                    })
                  }
                  disabled={stopEndlessLoopMutation.isPending}
                  className="rounded border-input"
                />
                Stop endless loop after current iteration
              </label>
            </div>
          )}
          <WorkflowTabContent
            ticketId={undefined}
            hasWorkflow={hasWorkflow}
            displayedState={displayedState}
            displayedWorkflowName={displayedWorkflowName}
            hasMultipleWorkflows={hasMultipleWorkflows}
            workflows={instanceIds}
            workflowLabels={selectorLabels}
            selectedWorkflow={selectedInstanceId}
            onSelectWorkflow={setSelectedInstanceId}
            isOrchestrated={isOrchestrated}
            hasActivePhase={hasActivePhase}
            activeAgents={activeAgents}
            sessions={sessions}
            logPanelCollapsed={logPanelCollapsed}
            onToggleLogPanel={() => setLogPanelCollapsed((p) => !p)}
            selectedPanelAgent={selectedPanelAgent}
            onAgentSelect={setSelectedPanelAgent}
            onStop={() =>
              currentProject &&
              stopMutation.mutate({
                projectId: currentProject,
                params: {
                  workflow: displayedState?.workflow || undefined,
                  instance_id: resolvedInstanceId || undefined,
                },
              })
            }
            stopPending={stopMutation.isPending}
            onRetryFailed={(sessionId) =>
              currentProject &&
              retryFailedMutation.mutate({
                projectId: currentProject,
                params: {
                  workflow: displayedState?.workflow ?? '',
                  session_id: sessionId,
                  instance_id: resolvedInstanceId || undefined,
                },
              })
            }
            retryingSessionId={
              retryFailedMutation.isPending
                ? (retryFailedMutation.variables?.params.session_id ?? null)
                : null
            }
            onTakeControl={(sessionId) => {
              if (!currentProject) return
              const agent = Object.values(activeAgents).find((a) => a.session_id === sessionId)
              takeControlMutation.mutate(
                {
                  projectId: currentProject,
                  params: {
                    workflow: displayedState?.workflow ?? '',
                    session_id: sessionId,
                    instance_id: resolvedInstanceId || undefined,
                  },
                },
                { onSuccess: (data) => pushToStore(data.session_id, agent?.agent_type ?? 'agent') }
              )
            }}
            takeControlPending={takeControlMutation.isPending}
            onResumeSession={(sessionId) => {
              if (!currentProject) return
              resumeSessionMutation.mutate(
                { projectId: currentProject, params: { session_id: sessionId } },
                { onSuccess: (data) => pushToStore(data.session_id, 'agent') }
              )
            }}
            resumeSessionPending={resumeSessionMutation.isPending}
            projectFindings={projectFindings}
            onContinue={(instructions) =>
              currentProject && continueMutation.mutate({
                projectId: currentProject,
                params: { instance_id: resolvedInstanceId || undefined, instructions: instructions || undefined },
              })
            }
            continuePending={continueMutation.isPending}
            onFail={(reason) =>
              currentProject && failMutation.mutate({
                projectId: currentProject,
                params: { instance_id: resolvedInstanceId || undefined, reason },
              })
            }
            failPending={failMutation.isPending}
          />
        </>
      )}

      {/* Delete Confirmation Dialog */}
      <ConfirmDialog
        open={!!deleteTargetId}
        onClose={() => setDeleteTargetId(null)}
        onConfirm={() => {
          if (deleteTargetId && currentProject) {
            deleteMutation.mutate({ projectId: currentProject, instanceId: deleteTargetId })
          }
        }}
        title="Delete Workflow Instance"
        message="Are you sure you want to delete this workflow instance? This will remove the instance and all associated agent sessions."
        confirmLabel="Delete"
        variant="destructive"
      />
    </div>
  )
}
