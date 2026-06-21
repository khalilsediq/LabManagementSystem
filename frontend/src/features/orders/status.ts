type Tone = 'neutral' | 'ok' | 'warn' | 'danger';

// Maps an order status to a badge tone.
export function statusTone(status: string): Tone {
  switch (status) {
    case 'completed':
      return 'ok';
    case 'cancelled':
      return 'danger';
    case 'in_progress':
    case 'collected':
      return 'warn';
    default:
      return 'neutral';
  }
}

// Maps a result flag to a badge tone.
export function flagTone(flag: string): Tone {
  switch (flag) {
    case 'none':
      return 'ok';
    case 'low':
    case 'high':
    case 'abnormal':
      return 'danger';
    case 'no_range':
      return 'warn';
    default:
      return 'neutral';
  }
}

const LABELS: Record<string, string> = {
  none: 'Normal',
  low: 'Low',
  high: 'High',
  abnormal: 'Abnormal',
  no_range: 'No range',
};

export function flagLabel(flag: string): string {
  return LABELS[flag] ?? flag;
}
