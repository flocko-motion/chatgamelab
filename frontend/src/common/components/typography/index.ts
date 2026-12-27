/**
 * Semantic Typography Components
 * 
 * These components encode information hierarchy - choose based on WHAT the text represents,
 * not how you want it to look.
 * 
 * Each has one size, from the theme's scale; there is no size to pass. If no
 * component fits the intent, add one here.
 *
 * Headings:
 * - PageTitle: Main page heading (h1)
 * - SectionTitle: Section heading within a page (h2)
 * - CardTitle: Card/panel heading (h3)
 * - SubsectionTitle: One of several entries below such a heading (h4)
 * - ItemTitle: The name of one item in a list or grid (h3, small)
 *
 * Text:
 * - EmphasisText: A line that stands out, such as a total (20px)
 * - StatusText: What an otherwise empty page is doing (18px)
 * - LeadText: The text that carries a page or dialog (16px)
 * - BodyText: Paragraphs, descriptions, cells (14px)
 * - ItemText: A line in the colour of what it sits in: menu entry, name, alert message (14px)
 * - HelperText: Secondary/muted descriptions (14px)
 * - ErrorText: Error messages (14px)
 * - Label: Form field labels, metadata labels (14px)
 * - FinePrint: Notes a user can do without (12px)
 * - Kicker: A short label above or beside a heading
 */

export { PageTitle, type PageTitleProps } from './PageTitle';
export { SectionTitle, type SectionTitleProps } from './SectionTitle';
export { CardTitle, type CardTitleProps } from './CardTitle';
export { SubsectionTitle } from './SubsectionTitle';
export { ItemTitle, type ItemTitleProps } from './ItemTitle';
export { EmphasisText } from './EmphasisText';
export { StatusText } from './StatusText';
export { LeadText } from './LeadText';
export { BodyText } from './BodyText';
export { ItemText } from './ItemText';
export { HelperText } from './HelperText';
export { ErrorText } from './ErrorText';
export { Label, type LabelProps } from './Label';
export { FinePrint } from './FinePrint';
export { Kicker, type KickerProps } from './Kicker';
export type { SizedTextProps } from './types';
