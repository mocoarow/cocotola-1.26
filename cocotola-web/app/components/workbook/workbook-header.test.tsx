import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ActionFunctionArgs, createRoutesStub } from "react-router";
import { describe, expect, it, vi } from "vitest";
import i18n from "~/i18n/config";
import { WorkbookHeader } from "./workbook-header";

function renderHeader(saveAction: (args: ActionFunctionArgs) => unknown = () => ({ ok: true })) {
  const Stub = createRoutesStub([
    {
      path: "/workbooks/:workbookId",
      Component: () => (
        <WorkbookHeader title="Phrasal verbs" description="Common phrasal verbs" language="fr" />
      ),
      HydrateFallback: () => null,
      action: saveAction,
    },
  ]);
  render(<Stub initialEntries={["/workbooks/wb-1"]} />);
  return userEvent.setup();
}

async function submitSave(user: ReturnType<typeof userEvent.setup>) {
  await user.click(
    await screen.findByRole("button", { name: i18n.t("workbooks.detail.editWorkbook") }),
  );
  await user.click(screen.getByRole("button", { name: i18n.t("common.save") }));
}

async function saveOnce(user: ReturnType<typeof userEvent.setup>) {
  await submitSave(user);
  await screen.findByRole("button", { name: i18n.t("workbooks.detail.editWorkbook") });
}

describe("WorkbookHeader", () => {
  it("should leave edit mode when the save succeeds", async () => {
    // given
    const user = renderHeader();

    // when
    await submitSave(user);

    // then
    expect(
      await screen.findByRole("button", { name: i18n.t("workbooks.detail.editWorkbook") }),
    ).toBeInTheDocument();
  });

  it("should submit the title, description and language when saving", async () => {
    // given
    const submitted = vi.fn();
    const user = renderHeader(async ({ request }) => {
      submitted(Object.fromEntries(await request.formData()));
      return { ok: true };
    });

    // when
    await saveOnce(user);

    // then
    expect(submitted).toHaveBeenCalledWith({
      intent: "updateTitle",
      title: "Phrasal verbs",
      description: "Common phrasal verbs",
      language: "fr",
    });
  });

  it("should stay in edit mode when the save is rejected", async () => {
    // given
    const user = renderHeader(() => ({ ok: false, errorKey: "workbooks.detail.errors.invalid" }));

    // when
    await submitSave(user);

    // then
    expect(await screen.findByText(i18n.t("workbooks.detail.errors.invalid"))).toBeInTheDocument();
  });

  it("should stay in edit mode when editing again after a save", async () => {
    // given
    const user = renderHeader();
    await saveOnce(user);

    // when
    await user.click(screen.getByRole("button", { name: i18n.t("workbooks.detail.editWorkbook") }));

    // then
    expect(screen.getByLabelText(i18n.t("workbooks.detail.titleLabel"))).toBeInTheDocument();
  });
});
