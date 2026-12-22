import React from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  Fieldset,
  FormGroup,
  Label,
  Radio,
  Select,
  TextInput
} from '@trussworks/react-uswds';
import { NotSelectedReason } from 'gql/generated/graphql';

import usePlanTranslation from 'hooks/usePlanTranslation';
import {
  Bool,
  getKeys,
  isTranslationFieldPropertiesWithOptions,
  TranslationFieldPropertiesWithOptionsAndChildren
} from 'types/translation';
import { convertCamelCaseToKebabCase } from 'utils/modelPlan';

const WaiverSurveyQuestion = ({
  fieldName,
  questionConfig,
  value,
  methods,
  inputRef
}: {
  fieldName: string;
  questionConfig: TranslationFieldPropertiesWithOptionsAndChildren<Bool, void>;
  value: boolean | null | undefined;
  methods: ReturnType<typeof useForm<any>>;
  inputRef?: React.Ref<any>;
}) => {
  const waiverAssessmentSurveyConfig = usePlanTranslation(
    'waiverAssessmentSurvey'
  );

  const { control, setValue, watch } = methods;
  const { gqlField, childRelation } = questionConfig;

  const kebabName = convertCamelCaseToKebabCase(gqlField);

  const childOptionNoConfig = childRelation?.[Bool.false]?.[0]?.();
  const childOptionNoName = childOptionNoConfig?.gqlField || '';

  const childOptionNo = watch(childOptionNoName);

  const childOptionOtherName =
    childOptionNoConfig &&
    isTranslationFieldPropertiesWithOptions(childOptionNoConfig) &&
    childOptionNoConfig.optionsRelatedInfo?.[
      'OTHER' as keyof typeof childOptionNoConfig.optionsRelatedInfo
    ];

  const childOptionOtherConfig =
    waiverAssessmentSurveyConfig[
      childOptionOtherName as keyof typeof waiverAssessmentSurveyConfig
    ];

  return (
    <>
      <div className="display-flex flex-column">
        <Fieldset>
          <Radio
            id={`${kebabName}-true`}
            data-testid={`${kebabName}-true`}
            className="margin-top-0 margin-right-1"
            name={fieldName}
            inputRef={inputRef}
            label={
              <span
                className="display-flex flex-align-center"
                style={{ gap: '4px' }}
              >
                {questionConfig.options[Bool.true]}
              </span>
            }
            value="TRUE"
            checked={value === true}
            onChange={() => {
              setValue(gqlField, true, {
                shouldValidate: true,
                shouldDirty: true,
                shouldTouch: true
              });

              if (childOptionNoName && watch(childOptionNoName) !== null) {
                setValue(childOptionNoName, null, {
                  shouldValidate: true,
                  shouldDirty: true,
                  shouldTouch: true
                });
              }

              if (
                childOptionOtherName &&
                watch(childOptionOtherName) !== null
              ) {
                setValue(childOptionOtherName, null, {
                  shouldValidate: true,
                  shouldDirty: true,
                  shouldTouch: true
                });
              }
            }}
          />

          <Radio
            id={`${kebabName}-false`}
            data-testid={`${kebabName}-false`}
            className="margin-top-0 margin-right-1"
            name={fieldName}
            label={
              <span
                className="display-flex flex-align-center"
                style={{ gap: '4px' }}
              >
                {questionConfig.options[Bool.false]}
              </span>
            }
            value="FALSE"
            checked={value === false}
            onChange={() => {
              setValue(gqlField, false, {
                shouldValidate: true,
                shouldDirty: true,
                shouldTouch: true
              });
            }}
          />
        </Fieldset>

        {value === false && childOptionNoConfig && (
          <FormGroup className="margin-left-4 margin-top-1">
            <Label
              htmlFor={convertCamelCaseToKebabCase(childOptionNoName)}
              className="text-normal"
            >
              {childOptionNoConfig.label}
            </Label>

            <p
              className="text-base margin-y-1"
              id={`${convertCamelCaseToKebabCase(childOptionNoName)}-help`}
            >
              {childOptionNoConfig.sublabel}
            </p>

            <Controller
              name={childOptionNoName}
              control={control}
              render={({ field: { ref: childRef, ...childField } }) => {
                const selectOptions = isTranslationFieldPropertiesWithOptions(
                  childOptionNoConfig
                )
                  ? childOptionNoConfig.options
                  : {};

                return (
                  <Select
                    {...childField}
                    inputRef={childRef}
                    id={convertCamelCaseToKebabCase(childOptionNoName)}
                    aria-describedby={
                      childOptionNoConfig.sublabel
                        ? `${convertCamelCaseToKebabCase(childOptionNoName)}-help`
                        : undefined
                    }
                    value={childField.value || 'default'}
                    onChange={e => {
                      const selectedVal = e.target.value;

                      childField.onChange(
                        selectedVal === 'default' ? null : selectedVal
                      );

                      if (
                        childOptionOtherName &&
                        watch(childOptionOtherName) !== null
                      ) {
                        setValue(childOptionOtherName, null, {
                          shouldValidate: true,
                          shouldDirty: true,
                          shouldTouch: true
                        });
                      }
                    }}
                  >
                    <option value="default">- Select -</option>
                    {getKeys(selectOptions).map(option => {
                      return (
                        <option
                          key={`select-${convertCamelCaseToKebabCase(option)}`}
                          value={option}
                        >
                          {selectOptions[option]}
                        </option>
                      );
                    })}
                  </Select>
                );
              }}
            />
          </FormGroup>
        )}

        {value === false &&
          childOptionNo === NotSelectedReason.OTHER &&
          childOptionOtherName && (
            <FormGroup className="margin-left-4 margin-top-2">
              <Label
                htmlFor={convertCamelCaseToKebabCase(childOptionOtherName)}
                className="text-normal"
              >
                {childOptionOtherConfig.label}
              </Label>

              <Controller
                name={childOptionOtherName}
                control={control}
                render={({ field: { ref: childRef, ...childField } }) => (
                  <TextInput
                    {...childField}
                    inputRef={childRef}
                    id={convertCamelCaseToKebabCase(childOptionOtherName)}
                    data-testid={convertCamelCaseToKebabCase(
                      childOptionOtherName
                    )}
                    type="text"
                    value={childField.value ?? ''}
                  />
                )}
              />
            </FormGroup>
          )}
      </div>
    </>
  );
};

export default WaiverSurveyQuestion;
