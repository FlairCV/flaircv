// @vitest-environment jsdom
// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SkillGroupNamesCard } from './skill-group-names-card';

const namesMock = vi.hoisted(() => vi.fn());
const updateMock = vi.hoisted(() => vi.fn());

vi.mock('../hooks/useSkillGroupNames', () => ({
  useSkillGroupNames: namesMock,
  useUpdateSkillGroupNames: () => ({ mutate: updateMock, isPending: false }),
}));

const LABELS: Record<string, string> = { technical: 'Technical', soft: 'Soft Skills' };

function renderCard(groups: unknown[]) {
  namesMock.mockReturnValue({ data: { language_code: 'ro', language_label: 'Română', groups } });
  render(<SkillGroupNamesCard categoryLabel={(c) => LABELS[c] ?? c} />);
}

const GROUPS = [
  { key: 'technical', category: 'technical', automatic: 'Tehnice', custom: 'Competențe tehnice' },
  { key: 'soft', category: 'soft', automatic: 'Competențe personale' },
  { key: 'contabilitate', category: 'Contabilitate', automatic: 'Contabilitate' },
];

describe('SkillGroupNamesCard', () => {
  afterEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it('renders nothing without skill groups', () => {
    const { container } = (() => {
      namesMock.mockReturnValue({ data: { language_code: 'en', language_label: 'English', groups: [] } });
      return render(<SkillGroupNamesCard categoryLabel={(c) => c} />);
    })();
    expect(container.innerHTML).toBe('');
  });

  it('summarises the CV language and how many names are the user’s own', () => {
    renderCard(GROUPS);
    expect(screen.getByText('Group names on your CV')).toBeTruthy();
    expect(screen.getByText('Română · 1 of 3 set by you')).toBeTruthy();
    expect(screen.queryByRole('textbox')).toBeNull();
  });

  it('shows each group with the automatic name as placeholder and the user’s own as value', () => {
    renderCard(GROUPS);
    fireEvent.click(screen.getByRole('button', { name: /Group names on your CV/ }));

    const technical = screen.getByLabelText('Technical') as HTMLInputElement;
    expect(technical.value).toBe('Competențe tehnice');
    expect(technical.placeholder).toBe('Tehnice');
    const soft = screen.getByLabelText('Soft Skills') as HTMLInputElement;
    expect(soft.value).toBe('');
    expect(soft.placeholder).toBe('Competențe personale');
    expect((screen.getByLabelText('Contabilitate') as HTMLInputElement).maxLength).toBe(60);
  });

  it('saves only non-empty names, trimmed', () => {
    renderCard(GROUPS);
    fireEvent.click(screen.getByRole('button', { name: /Group names on your CV/ }));
    const save = screen.getByRole('button', { name: /Save names/ }) as HTMLButtonElement;
    expect(save.disabled).toBe(true);

    fireEvent.change(screen.getByLabelText('Soft Skills'), { target: { value: '  Abilități personale ' } });
    fireEvent.change(screen.getByLabelText('Technical'), { target: { value: '' } });
    expect(save.disabled).toBe(false);
    fireEvent.click(save);

    expect(updateMock).toHaveBeenCalledWith({ soft: 'Abilități personale' }, expect.any(Object));
  });

  it('cancel discards changes', () => {
    renderCard(GROUPS);
    fireEvent.click(screen.getByRole('button', { name: /Group names on your CV/ }));
    fireEvent.change(screen.getByLabelText('Technical'), { target: { value: 'Altceva' } });
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    fireEvent.click(screen.getByRole('button', { name: /Group names on your CV/ }));
    expect((screen.getByLabelText('Technical') as HTMLInputElement).value).toBe('Competențe tehnice');
    expect(updateMock).not.toHaveBeenCalled();
  });
});
