import {
  ActivityIndicator,
  Pressable,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import type {TextInputProps, ViewProps} from 'react-native';

import {colors, radius, spacing} from '../theme';

export function Card({style, children, ...rest}: ViewProps) {
  return (
    <View style={[styles.card, style]} {...rest}>
      {children}
    </View>
  );
}

export function ScreenTitle({title, subtitle}: {title: string; subtitle?: string}) {
  return (
    <View style={{marginBottom: spacing.lg}}>
      <Text style={styles.title}>{title}</Text>
      {subtitle ? <Text style={styles.subtitle}>{subtitle}</Text> : null}
    </View>
  );
}

export function Button({
  label,
  onPress,
  variant = 'primary',
  disabled,
  busy,
}: {
  label: string;
  onPress: () => void;
  variant?: 'primary' | 'secondary' | 'danger';
  disabled?: boolean;
  busy?: boolean;
}) {
  const palette = {
    primary: {bg: colors.primary, fg: colors.primaryText},
    secondary: {bg: '#e8edf5', fg: colors.text},
    danger: {bg: colors.danger, fg: '#fff'},
  }[variant];
  return (
    <Pressable
      onPress={onPress}
      disabled={disabled || busy}
      style={({pressed}) => [
        styles.button,
        {backgroundColor: palette.bg, opacity: disabled || busy ? 0.6 : pressed ? 0.85 : 1},
      ]}>
      {busy ? (
        <ActivityIndicator color={palette.fg} />
      ) : (
        <Text style={[styles.buttonText, {color: palette.fg}]}>{label}</Text>
      )}
    </Pressable>
  );
}

export function Field({
  label,
  error,
  ...rest
}: {label: string; error?: string} & TextInputProps) {
  return (
    <View style={{marginBottom: spacing.md}}>
      <Text style={styles.label}>{label}</Text>
      <TextInput
        style={[styles.input, error ? styles.inputError : null]}
        placeholderTextColor={colors.textMuted}
        {...rest}
      />
      {error ? <Text style={styles.errorText}>{error}</Text> : null}
    </View>
  );
}

export function Badge({label, tone = 'neutral'}: {label: string; tone?: 'neutral' | 'ok' | 'warn' | 'danger'}) {
  const tones = {
    neutral: {bg: '#eef1f6', fg: colors.textMuted},
    ok: {bg: colors.okBg, fg: colors.ok},
    warn: {bg: colors.warnBg, fg: colors.warnText},
    danger: {bg: colors.dangerBg, fg: colors.danger},
  }[tone];
  return (
    <View style={[styles.badge, {backgroundColor: tones.bg}]}>
      <Text style={[styles.badgeText, {color: tones.fg}]}>{label}</Text>
    </View>
  );
}

export function Banner({message, tone = 'danger'}: {message: string; tone?: 'danger' | 'warn' | 'ok'}) {
  const tones = {
    danger: {bg: colors.dangerBg, fg: colors.danger},
    warn: {bg: colors.warnBg, fg: colors.warnText},
    ok: {bg: colors.okBg, fg: colors.ok},
  }[tone];
  return (
    <View style={[styles.banner, {backgroundColor: tones.bg}]}>
      <Text style={{color: tones.fg}}>{message}</Text>
    </View>
  );
}

export function EmptyState({message}: {message: string}) {
  return (
    <View style={styles.empty}>
      <Text style={styles.emptyText}>{message}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
    borderRadius: radius.md,
    borderWidth: 1,
    borderColor: colors.border,
    padding: spacing.lg,
  },
  title: {fontSize: 22, fontWeight: '700', color: colors.text},
  subtitle: {fontSize: 14, color: colors.textMuted, marginTop: 2},
  button: {
    paddingVertical: spacing.sm + 2,
    paddingHorizontal: spacing.lg,
    borderRadius: radius.sm,
    alignItems: 'center',
    justifyContent: 'center',
    minWidth: 96,
  },
  buttonText: {fontWeight: '600'},
  label: {fontSize: 13, color: colors.textMuted, marginBottom: 4},
  input: {
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: radius.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    backgroundColor: '#fff',
    color: colors.text,
  },
  inputError: {borderColor: colors.danger},
  errorText: {color: colors.danger, fontSize: 12, marginTop: 2},
  badge: {paddingHorizontal: spacing.sm, paddingVertical: 2, borderRadius: 999, alignSelf: 'flex-start'},
  badgeText: {fontSize: 12, fontWeight: '600'},
  banner: {padding: spacing.md, borderRadius: radius.sm, marginBottom: spacing.md},
  empty: {padding: spacing.xl, alignItems: 'center'},
  emptyText: {color: colors.textMuted},
});
