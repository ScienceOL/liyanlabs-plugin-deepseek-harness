import { useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type {
  ApprovalDecision,
  PendingApprovalDTO,
  QuestionAnswerInput,
} from "../shared/contract";
import type { RespondApprovalInput } from "../shared/hooks";
import type { DeepSeekHarnessLabels } from "../shared/translations";

interface ApprovalCardProps {
  approval: PendingApprovalDTO;
  copy: DeepSeekHarnessLabels;
  busy: boolean;
  onRespond: (input: RespondApprovalInput) => Promise<boolean>;
}

export function ApprovalCard({
  approval,
  copy,
  busy,
  onRespond,
}: ApprovalCardProps) {
  const [selectedByQuestion, setSelectedByQuestion] = useState<
    Record<string, string[]>
  >({});
  const [customByQuestion, setCustomByQuestion] = useState<
    Record<string, string>
  >({});

  const toggleOption = (
    questionId: string,
    optionLabel: string,
    multiSelect: boolean,
  ) => {
    setSelectedByQuestion((current) => {
      const existing = current[questionId] ?? [];
      if (multiSelect) {
        const next = existing.includes(optionLabel)
          ? existing.filter((entry) => entry !== optionLabel)
          : [...existing, optionLabel];
        return { ...current, [questionId]: next };
      }
      const next = existing[0] === optionLabel ? [] : [optionLabel];
      return { ...current, [questionId]: next };
    });
  };

  const updateCustom = (questionId: string, value: string) => {
    setCustomByQuestion((current) => ({ ...current, [questionId]: value }));
  };

  const submitDecision = (decision: ApprovalDecision) => {
    if (approval.kind === "user_questions" && decision === "submit") {
      const answers: QuestionAnswerInput[] = (approval.questions ?? []).map(
        (question) => {
          const selected = selectedByQuestion[question.id] ?? [];
          const custom = (customByQuestion[question.id] ?? "").trim();
          const entry: QuestionAnswerInput = { id: question.id };
          if (selected.length > 0) entry.selected = selected;
          if (custom) entry.custom = custom;
          return entry;
        },
      );
      void onRespond({
        threadId: approval.threadId,
        approvalId: approval.approvalId,
        decision,
        answers,
      });
      return;
    }
    void onRespond({
      threadId: approval.threadId,
      approvalId: approval.approvalId,
      decision,
    });
  };

  const defaultTitle =
    approval.kind === "user_questions"
      ? copy.approvalQuestionsTitle
      : copy.approvalToolTitle;
  const singleQuestion =
    approval.kind === "user_questions" && approval.questions?.length === 1
      ? approval.questions[0]
      : undefined;

  return (
    <section
      className="dsh-plugin-approval"
      aria-label={copy.approvalRequired}
      data-testid={`approval-card-${approval.approvalId}`}
    >
      <div className="dsh-plugin-approval-head">
        <span className="dsh-plugin-approval-title">
          <span className="dsh-plugin-dot" data-tone="warn" />
          <span>{approval.title || defaultTitle}</span>
        </span>
        <span className="dsh-plugin-approval-tag">
          {copy.approvalRequired}
        </span>
      </div>

      {approval.toolName ? (
        <div className="dsh-plugin-thread-meta">
          <span className="dsh-plugin-chip dsh-plugin-mono">
            {approval.toolName}
          </span>
        </div>
      ) : null}

      {approval.summary ? (
        <p className="dsh-plugin-muted" style={{ fontSize: 12.5 }}>
          {approval.summary}
        </p>
      ) : null}

      {approval.reason && approval.reason !== approval.summary ? (
        <pre className="dsh-plugin-codeblock">{approval.reason}</pre>
      ) : null}

      {approval.kind === "user_questions" &&
      approval.questions &&
      approval.questions.length > 0 ? (
        <div className="dsh-plugin-turn">
          {approval.questions.map((question) => {
            const selected = selectedByQuestion[question.id] ?? [];
            return (
              <div key={question.id} className="dsh-plugin-question">
                {question.header ? (
                  <span className="dsh-plugin-chip">{question.header}</span>
                ) : null}
                <span>{question.question}</span>
                {question.detail ? (
                  <span className="dsh-plugin-muted" style={{ fontSize: 12 }}>
                    {question.detail}
                  </span>
                ) : null}
                {question.options && question.options.length > 0 ? (
                  <div className="dsh-plugin-option-row">
                    {question.options.map((option) => {
                      const isSelected = selected.includes(option.label);
                      return (
                        <Button
                          key={option.label}
                          type="button"
                          size="xs"
                          variant={isSelected ? "default" : "outline"}
                          aria-pressed={isSelected}
                          title={option.description}
                          onClick={() =>
                            toggleOption(
                              question.id,
                              option.label,
                              Boolean(question.multiSelect),
                            )
                          }
                        >
                          {option.label}
                        </Button>
                      );
                    })}
                  </div>
                ) : null}
                <Input
                  value={customByQuestion[question.id] ?? ""}
                  onChange={(event) =>
                    updateCustom(question.id, event.target.value)
                  }
                  placeholder={copy.answerPlaceholder}
                  aria-label={question.question}
                />
              </div>
            );
          })}
          <div className="dsh-plugin-approval-actions">
            <Button
              type="button"
              size="sm"
              disabled={busy}
              onClick={() => submitDecision("submit")}
            >
              {busy ? <Loader size={14} aria-hidden /> : null}
              {singleQuestion?.approveLabel || copy.submitAnswers}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              disabled={busy}
              onClick={() => submitDecision("cancelled")}
            >
              {singleQuestion?.rejectLabel || copy.cancel}
            </Button>
          </div>
        </div>
      ) : (
        <div className="dsh-plugin-approval-actions">
          <Button
            type="button"
            size="sm"
            disabled={busy}
            onClick={() => submitDecision("allowed-once")}
          >
            {busy ? <Loader size={14} aria-hidden /> : null}
            {copy.allowOnce}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => submitDecision("rejected")}
          >
            {copy.reject}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="ghost"
            disabled={busy}
            onClick={() => submitDecision("cancelled")}
          >
            {copy.cancel}
          </Button>
        </div>
      )}
    </section>
  );
}
