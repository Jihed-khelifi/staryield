"use client";

import { Controller } from "react-hook-form";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useI18n } from "@/i18n/i18n-provider";
import { useSchemaForm } from "@/lib/forms/use-schema-form";
import { natalSchema } from "@/lib/schemas/calculator";
import { encodeFragment } from "@/lib/astro/fragment";
import { PlaceCombobox } from "@/components/astrology/place-combobox";
import { DatePartsInput } from "@/components/ui/date-parts-input";
import { Button } from "@/components/ui/button";
import { BIRTH_DATA_NOTICE } from "@/components/calculators/birth-data-notice";

export function BirthSentence() {
  const { text, locale } = useI18n();
  const router = useRouter();
  const {
    control,
    handleSubmit,
    setValue,
    formState: { errors, isSubmitting },
  } = useSchemaForm(natalSchema, {
    defaultValues: {
      birth: { day: "", month: "", year: "", time: "" },
      place: null,
      timeUnknown: true,
      houseSystem: "placidus",
    },
  });
  return (
    <section id="your-stars" className="mk-section mk-night mk-sky figma-section">
      <div className="mk-inner">
        <form
          noValidate
          onSubmit={handleSubmit((values) =>
            router.push(`/${locale}/calculators/natal-chart${encodeFragment("natal-chart", values)}`),
          )}
        >
          <h2 className="mk-label">{text("Your free natal chart")}</h2>
          <div className="mk-sentence">
            <span>{text("I was born on")}</span>
            <Controller
              control={control}
              name="birth"
              render={({ field }) => (
                <DatePartsInput
                  {...field}
                  withTime
                  className="mk-date"
                  aria-label={text("Date and time of birth")}
                  aria-invalid={!!errors.birth}
                  aria-describedby={errors.birth ? "stars-birth" : undefined}
                  onChange={(next) => {
                    setValue("timeUnknown", !next.time, { shouldValidate: false });
                    field.onChange(next);
                  }}
                />
              )}
            />
          </div>
          {errors.birth && (
            <p className="mk-error" role="alert" id="stars-birth">
              {errors.birth.message}
            </p>
          )}
          <div className="mk-sentence">
            <label htmlFor="stars-place">{text("In")}</label>
            <Controller
              control={control}
              name="place"
              render={({ field }) => (
                <PlaceCombobox
                  {...field}
                  id="stars-place"
                  aria-label={text("Birthplace")}
                  value={field.value ?? null}
                  placeholder={text("Search a city")}
                  inputClassName="mk-city"
                  aria-invalid={!!errors.place}
                  aria-describedby={errors.place ? "stars-location" : undefined}
                />
              )}
            />
          </div>
          {errors.place && (
            <p className="mk-error" role="alert" id="stars-location">
              {errors.place.message}
            </p>
          )}
          <div className="mk-actions">
            <Button type="submit" variant="primary" size="l" disabled={isSubmitting}>
              {text("Read my stars")}
            </Button>
            <p>{text("If you don’t know your birth time, leave it blank.")}</p>
          </div>
          <p className="mk-notice">{text(BIRTH_DATA_NOTICE)}</p>
          <div className="mk-links">
            {(["astrology", "path-of-life", "tarot-birth-card"] as const).map((kind, i) => (
              <Link key={kind} href={`/${locale}/calculators/${kind}`}>
                {text(["Sun sign", "Life Path number", "Tarot birth card"][i])}
              </Link>
            ))}
          </div>
        </form>
      </div>
    </section>
  );
}
