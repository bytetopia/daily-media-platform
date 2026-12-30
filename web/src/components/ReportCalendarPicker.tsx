import {
  Box,
  ButtonBase,
  Dialog,
  DialogContent,
  Divider,
  IconButton,
  Link,
  Popover,
  Stack,
  Typography,
  useMediaQuery,
  useTheme,
} from '@mui/material';
import ChevronLeftRoundedIcon from '@mui/icons-material/ChevronLeftRounded';
import ChevronRightRoundedIcon from '@mui/icons-material/ChevronRightRounded';
import CloseRoundedIcon from '@mui/icons-material/CloseRounded';
import { useEffect, useMemo, useState } from 'react';
import type { ReportDateSummary } from '../types/api';

const WEEKDAYS = ['一', '二', '三', '四', '五', '六', '日'] as const;

interface YearMonth {
  year: number;
  month: number; // 1-12
}

function parseYearMonth(dateStr: string | undefined): YearMonth | null {
  if (!dateStr) {
    return null;
  }
  const match = /^(\d{4})-(\d{2})/.exec(dateStr.trim());
  if (!match) {
    return null;
  }
  const year = Number(match[1]);
  const month = Number(match[2]);
  if (!Number.isInteger(year) || !Number.isInteger(month) || month < 1 || month > 12) {
    return null;
  }
  return { year, month };
}

function getCurrentYearMonth(): YearMonth {
  const now = new Date();
  return {
    year: now.getFullYear(),
    month: now.getMonth() + 1,
  };
}

function formatDateKey(year: number, month: number, day: number): string {
  return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

function formatMonthHeader(year: number, month: number): string {
  return `${year}年${String(month).padStart(2, '0')}月`;
}

function shiftYearMonth(current: YearMonth, deltaMonths: number): YearMonth {
  const totalMonths = current.year * 12 + (current.month - 1) + deltaMonths;
  const nextYear = Math.floor(totalMonths / 12);
  const nextMonth = ((totalMonths % 12) + 12) % 12 + 1;
  return { year: nextYear, month: nextMonth };
}

export interface ReportCalendarPickerProps {
  open: boolean;
  anchorEl: HTMLElement | null;
  onClose: () => void;
  selectedDate: string;
  dates: ReportDateSummary[];
  onSelectDate: (date: string) => void;
}

export function ReportCalendarPicker({
  open,
  anchorEl,
  onClose,
  selectedDate,
  dates,
  onSelectDate,
}: ReportCalendarPickerProps) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  const dateMap = useMemo(() => {
    const map = new Map<string, ReportDateSummary>();
    for (const entry of dates) {
      map.set(entry.report_date, entry);
    }
    return map;
  }, [dates]);

  const latestDate = useMemo(() => {
    if (dates.length === 0) {
      return null;
    }
    let latest = dates[0].report_date;
    for (const entry of dates) {
      if (entry.report_date > latest) {
        latest = entry.report_date;
      }
    }
    return latest;
  }, [dates]);

  const latestYearMonth = useMemo(() => parseYearMonth(latestDate ?? undefined), [latestDate]);

  const [viewMonth, setViewMonth] = useState<YearMonth>(
    () => parseYearMonth(selectedDate) ?? latestYearMonth ?? getCurrentYearMonth(),
  );

  useEffect(() => {
    if (!open) {
      return;
    }
    const target = parseYearMonth(selectedDate) ?? latestYearMonth ?? getCurrentYearMonth();
    setViewMonth(target);
  }, [open, selectedDate, latestYearMonth]);

  const calendarCells = useMemo(() => {
    const firstWeekdayMondayBased = (new Date(viewMonth.year, viewMonth.month - 1, 1).getDay() + 6) % 7;
    const daysInMonth = new Date(viewMonth.year, viewMonth.month, 0).getDate();
    const cells: Array<{ key: string; day: number | null; dateStr: string | null }> = [];

    for (let idx = 0; idx < firstWeekdayMondayBased; idx += 1) {
      cells.push({ key: `empty-${idx}`, day: null, dateStr: null });
    }
    for (let day = 1; day <= daysInMonth; day += 1) {
      const dateStr = formatDateKey(viewMonth.year, viewMonth.month, day);
      cells.push({ key: dateStr, day, dateStr });
    }
    return cells;
  }, [viewMonth]);

  const showBackToLatest = Boolean(
    latestDate &&
      latestYearMonth &&
      (selectedDate !== latestDate ||
        viewMonth.year !== latestYearMonth.year ||
        viewMonth.month !== latestYearMonth.month),
  );

  const handleSelectDay = (dateStr: string) => {
    onSelectDate(dateStr);
    onClose();
  };

  const handleJumpToLatest = () => {
    if (!latestDate) {
      return;
    }
    if (selectedDate !== latestDate) {
      onSelectDate(latestDate);
      onClose();
    } else if (latestYearMonth) {
      setViewMonth(latestYearMonth);
    }
  };

  const calendarBody = (
    <Box sx={{ width: isMobile ? '100%' : 308, p: isMobile ? 0 : 2 }}>
      <Stack direction="row" alignItems="center" justifyContent="space-between" sx={{ mb: 1.5 }}>
        <IconButton
          size="small"
          onClick={() => setViewMonth((prev) => shiftYearMonth(prev, -1))}
          aria-label="上个月"
        >
          <ChevronLeftRoundedIcon fontSize="small" />
        </IconButton>
        <Typography
          variant="subtitle2"
          fontWeight={700}
          sx={{ fontVariantNumeric: 'tabular-nums', letterSpacing: '0.01em' }}
        >
          {formatMonthHeader(viewMonth.year, viewMonth.month)}
        </Typography>
        <IconButton
          size="small"
          onClick={() => setViewMonth((prev) => shiftYearMonth(prev, 1))}
          aria-label="下个月"
        >
          <ChevronRightRoundedIcon fontSize="small" />
        </IconButton>
      </Stack>

      <Box
        sx={{
          display: 'grid',
          gridTemplateColumns: 'repeat(7, minmax(0, 1fr))',
          mb: 0.75,
        }}
      >
        {WEEKDAYS.map((label) => (
          <Typography
            key={label}
            variant="caption"
            color="text.secondary"
            align="center"
            sx={{ fontWeight: 600, py: 0.25 }}
          >
            {label}
          </Typography>
        ))}
      </Box>

      <Box
        sx={{
          display: 'grid',
          gridTemplateColumns: 'repeat(7, minmax(0, 1fr))',
          rowGap: 0.5,
          columnGap: 0.25,
        }}
      >
        {calendarCells.map((cell) => {
          if (cell.day === null || cell.dateStr === null) {
            return <Box key={cell.key} sx={{ height: 42 }} />;
          }

          const summary = dateMap.get(cell.dateStr);
          const hasReport = Boolean(summary);
          const isSelected = cell.dateStr === selectedDate;
          const showUnreviewedDot = Boolean(summary && !summary.is_reviewed);

          const dayInner = (
            <>
              <Box
                sx={{
                  width: 30,
                  height: 30,
                  borderRadius: '50%',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontSize: '0.84rem',
                  fontWeight: isSelected ? 700 : hasReport ? 600 : 400,
                  fontVariantNumeric: 'tabular-nums',
                  bgcolor: isSelected ? 'primary.main' : 'transparent',
                  color: isSelected
                    ? 'primary.contrastText'
                    : hasReport
                      ? 'text.primary'
                      : 'text.disabled',
                  opacity: hasReport || isSelected ? 1 : 0.45,
                  transition: 'background-color 140ms ease, color 140ms ease',
                }}
              >
                {cell.day}
              </Box>
              <Box
                sx={{
                  height: 8,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                }}
              >
                {showUnreviewedDot && (
                  <Box
                    component="span"
                    aria-label="未审阅"
                    sx={{
                      width: 6,
                      height: 6,
                      borderRadius: '50%',
                      bgcolor: 'error.main',
                      display: 'block',
                    }}
                  />
                )}
              </Box>
            </>
          );

          if (!hasReport) {
            return (
              <Box
                key={cell.key}
                aria-disabled="true"
                sx={{
                  height: 42,
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  justifyContent: 'center',
                  userSelect: 'none',
                  cursor: 'default',
                }}
              >
                {dayInner}
              </Box>
            );
          }

          return (
            <ButtonBase
              key={cell.key}
              onClick={() => handleSelectDay(cell.dateStr!)}
              aria-label={`${cell.dateStr}${showUnreviewedDot ? '，未审阅' : '，已审阅'}`}
              aria-pressed={isSelected}
              sx={{
                height: 42,
                borderRadius: 2,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center',
                '&:hover': {
                  bgcolor: isSelected ? 'transparent' : 'action.hover',
                },
                '&.Mui-focusVisible': {
                  outline: `2px solid ${theme.palette.primary.main}`,
                  outlineOffset: -2,
                },
              }}
            >
              {dayInner}
            </ButtonBase>
          );
        })}
      </Box>

      <Divider sx={{ my: 1.5 }} />

      <Stack direction="row" alignItems="center" justifyContent="space-between" spacing={1}>
        <Stack direction="row" alignItems="center" spacing={0.75}>
          <Box
            component="span"
            sx={{
              width: 6,
              height: 6,
              borderRadius: '50%',
              bgcolor: 'error.main',
              display: 'inline-block',
              flexShrink: 0,
            }}
          />
          <Typography variant="caption" color="text.secondary">
            未审阅
          </Typography>
        </Stack>

        {showBackToLatest && (
          <Link
            component="button"
            type="button"
            variant="caption"
            underline="hover"
            onClick={handleJumpToLatest}
            sx={{ fontWeight: 600, cursor: 'pointer' }}
          >
            回到最新
          </Link>
        )}
      </Stack>
    </Box>
  );

  if (isMobile) {
    return (
      <Dialog
        open={open}
        onClose={onClose}
        fullWidth
        maxWidth="xs"
        PaperProps={{
          sx: {
            borderRadius: 3,
            m: 2,
          },
        }}
      >
        <Stack
          direction="row"
          alignItems="center"
          justifyContent="space-between"
          sx={{ px: 2, pt: 1.5, pb: 0.5 }}
        >
          <Typography variant="subtitle2" fontWeight={700}>
            选择日报日期
          </Typography>
          <IconButton size="small" onClick={onClose} aria-label="关闭日历">
            <CloseRoundedIcon fontSize="small" />
          </IconButton>
        </Stack>
        <DialogContent sx={{ px: 2, pt: 1, pb: 2 }}>{calendarBody}</DialogContent>
      </Dialog>
    );
  }

  return (
    <Popover
      open={open}
      anchorEl={anchorEl}
      onClose={onClose}
      anchorOrigin={{ vertical: 'bottom', horizontal: 'left' }}
      transformOrigin={{ vertical: 'top', horizontal: 'left' }}
      slotProps={{
        paper: {
          elevation: 6,
          sx: {
            mt: 0.75,
            borderRadius: 3,
            border: `1px solid ${theme.palette.divider}`,
          },
        },
      }}
    >
      {calendarBody}
    </Popover>
  );
}
