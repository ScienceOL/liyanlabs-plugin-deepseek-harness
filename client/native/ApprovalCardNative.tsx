import { useState } from "react";
import {
  Button,
  Input,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type {
  ApprovalDecision,
  PendingApprovalDTO,
  QuestionAnswerInput,
} from "../shared/contract";
import type { DeepSeekHarnessWorkspaceModel } from "../shared/hooks";
import type { DeepSeekHarnessLabels } from "../shared/translations";

interface ApprovalCardNativeProps {
  approval: PendingApprovalDTO;
  copy: DeepSeekHarnessLabels;
  busy: boolean;
  onRespond: DeepSeekHarnessWorkspaceModel["conversation"]["respondApproval"];
}

export function ApprovalCardNative({
  approval,
  copy,
  busy,
  onRespond,
}: ApprovalCardNativeProps) {
  const { colors } = useThemeColors();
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

  const respond = (decision: ApprovalDecision) => {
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
    <View
      style={[
        styles.card,
        { backgroundColor: colors.surfaceRaised, borderColor: colors.warning },
      ]}
    >
      <Text style={[typography.bodySemibold, { color: colors.text }]}>
        {approval.title || defaultTitle}
      </Text>
      {approval.toolName ? (
        <Text
          style={[
            styles.code,
            { backgroundColor: colors.surface, color: colors.text },
          ]}
        >
          {approval.toolName}
        </Text>
      ) : null}
      {approval.summary ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {approval.summary}
        </Text>
      ) : null}
      {approval.reason && approval.reason !== approval.summary ? (
        <Text
          selectable
          style={[
            styles.code,
            { backgroundColor: colors.surface, color: colors.textSecondary },
          ]}
        >
          {approval.reason}
        </Text>
      ) : null}

      {approval.kind === "user_questions" &&
      approval.questions &&
      approval.questions.length > 0 ? (
        <View style={styles.sectionGap}>
          {approval.questions.map((question) => {
            const selected = selectedByQuestion[question.id] ?? [];
            return (
              <View key={question.id} style={styles.smallGap}>
                {question.header ? (
                  <Text
                    style={[
                      typography.footnote,
                      { color: colors.textTertiary },
                    ]}
                  >
                    {question.header}
                  </Text>
                ) : null}
                <Text style={[typography.captionMedium, { color: colors.text }]}>
                  {question.question}
                </Text>
                {question.detail ? (
                  <Text
                    style={[
                      typography.footnote,
                      { color: colors.textSecondary },
                    ]}
                  >
                    {question.detail}
                  </Text>
                ) : null}
                {question.options && question.options.length > 0 ? (
                  <View style={styles.rowWrap}>
                    {question.options.map((option) => (
                      <Button
                        key={option.label}
                        size="sm"
                        fullWidth={false}
                        variant={
                          selected.includes(option.label)
                            ? "primary"
                            : "secondary"
                        }
                        onPress={() =>
                          toggleOption(
                            question.id,
                            option.label,
                            Boolean(question.multiSelect),
                          )
                        }
                      >
                        {option.label}
                      </Button>
                    ))}
                  </View>
                ) : null}
                <Input
                  value={customByQuestion[question.id] ?? ""}
                  onChangeText={(text) =>
                    setCustomByQuestion((current) => ({
                      ...current,
                      [question.id]: text,
                    }))
                  }
                  placeholder={copy.answerPlaceholder}
                  size="sm"
                />
              </View>
            );
          })}
          <View style={styles.rowWrap}>
            <Button
              size="sm"
              fullWidth={false}
              loading={busy}
              onPress={() => respond("submit")}
            >
              {singleQuestion?.approveLabel || copy.submitAnswers}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              disabled={busy}
              onPress={() => respond("cancelled")}
            >
              {singleQuestion?.rejectLabel || copy.cancel}
            </Button>
          </View>
        </View>
      ) : (
        <View style={styles.rowWrap}>
          <Button
            size="sm"
            fullWidth={false}
            loading={busy}
            onPress={() => respond("allowed-once")}
          >
            {copy.allowOnce}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            fullWidth={false}
            disabled={busy}
            onPress={() => respond("rejected")}
          >
            {copy.reject}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            fullWidth={false}
            disabled={busy}
            onPress={() => respond("cancelled")}
          >
            {copy.cancel}
          </Button>
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  sectionGap: { gap: spacing.sm },
  smallGap: { gap: spacing.xs },
  card: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.md,
    gap: spacing.xs,
  },
  code: {
    fontFamily: "monospace",
    fontSize: 12,
    padding: spacing.sm,
    borderRadius: 6,
  },
  rowWrap: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm },
});
